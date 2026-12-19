package akp

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// customRolePolicyValidator parses the Casbin policy at plan time and reports
// the structural mistakes the server would otherwise surface as opaque
// Internal/InvalidArgument errors after apply: wrong field count per
// directive, unknown verbs, predefined-role subjects.
//
// Scope-correctness (org-only objects in a workspace policy and vice versa)
// is left to the server — it requires cross-attribute access (workspace) the
// per-attribute validator interface doesn't have.
type customRolePolicyValidator struct{}

func (customRolePolicyValidator) Description(context.Context) string {
	return "Casbin policy must use 4 fields per `p` line (sub, obj, act, resource) and 2 per `g` line; verbs must be get, create, update, or delete and subjects must not collide with predefined roles."
}

func (v customRolePolicyValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (customRolePolicyValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	errs, warning := validateCustomRolePolicy(req.ConfigValue.ValueString())
	for _, msg := range errs {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid custom_role policy", msg)
	}
	if warning != "" {
		resp.Diagnostics.AddAttributeWarning(req.Path, "Unsupported custom_role policy verb", warning)
	}
}

// validateCustomRolePolicy returns one error message per problem found, plus
// one warning that lists the lines using the `*` verb. It is implemented as a
// package-private function so unit tests can exercise it without constructing
// the framework's request/response plumbing.
func validateCustomRolePolicy(policy string) (errs []string, warning string) {
	var starLines []string
	for lineNum, raw := range strings.Split(policy, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		fields := splitAndTrim(line, ",")
		if len(fields) == 0 {
			continue
		}

		switch fields[0] {
		case "p":
			if len(fields) != 5 {
				errs = append(errs, fmt.Sprintf(
					"line %d: `p` policy expects 4 fields (sub, obj, act, resource), got %d in %q",
					lineNum+1, len(fields)-1, line,
				))
				continue
			}
			sub, act := fields[1], fields[3]
			if _, ok := predefinedRoleSubjects[sub]; ok {
				errs = append(errs, fmt.Sprintf(
					"line %d: subject %q is a predefined role; pick a different name",
					lineNum+1, sub,
				))
			}
			if act == "*" {
				starLines = append(starLines, strconv.Itoa(lineNum+1))
			} else if _, ok := knownPolicyVerbs[act]; !ok {
				errs = append(errs, fmt.Sprintf(
					"line %d: unknown verb %q; expected get, create, update, or delete",
					lineNum+1, act,
				))
			}
		case "g":
			if len(fields) != 3 {
				errs = append(errs, fmt.Sprintf(
					"line %d: `g` grouping expects 2 fields (subject, role), got %d in %q",
					lineNum+1, len(fields)-1, line,
				))
			}
		default:
			errs = append(errs, fmt.Sprintf(
				"line %d: unrecognized directive %q; only `p` and `g` are supported",
				lineNum+1, fields[0],
			))
		}
	}
	if len(starLines) > 0 {
		lines := "line " + starLines[0]
		if len(starLines) > 1 {
			lines = "lines " + strings.Join(starLines, ", ")
		}
		warning = fmt.Sprintf(
			"%s: verb \"*\" is not a wildcard, so it grants nothing. Use get, create, update, or delete as each object allows; newer Akuity Platform versions reject \"*\" when the role is created or updated.",
			lines,
		)
	}
	return errs, warning
}

func splitAndTrim(s, sep string) []string {
	parts := strings.Split(s, sep)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}

var knownPolicyVerbs = map[string]struct{}{
	"get":    {},
	"create": {},
	"update": {},
	"delete": {},
}

var predefinedRoleSubjects = map[string]struct{}{
	"role:organization/member": {},
	"role:organization/admin":  {},
	"role:organization/owner":  {},
	"role:workspace/admin":     {},
	"role:workspace/member":    {},
}
