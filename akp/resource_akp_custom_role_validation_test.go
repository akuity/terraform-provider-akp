package akp

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	tftypes "github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestValidateCustomRolePolicy(t *testing.T) {
	cases := map[string]struct {
		policy    string
		errCount  int
		errMatch  string // substring; only checked when non-empty
		warnMatch string
	}{
		"valid p rule (scope not enforced client-side)": {
			policy: `p, role:cluster-reader, workspace/instance/clusters, get, ws/inst/cl`,
		},
		"wildcard verb warns": {
			policy:    `p, role:foo, organization/apikeys, *, *`,
			warnMatch: `line 1: verb "*" is not a wildcard`,
		},
		"one warning lists every wildcard line": {
			policy: `p, role:foo, organization/apikeys, *, *
p, role:foo, organization/apikeys, get, *
p, role:foo, organization/teams, *, *`,
			warnMatch: `lines 1, 3: verb "*" is not a wildcard`,
		},
		"valid with comments and blank lines": {
			policy: `
# manage org api keys
p, role:foo, organization/apikeys, get, *

p, role:foo, organization/apikeys, create, *
`,
		},
		"valid grouping": {
			policy: `g, alice, role:foo`,
		},
		"five-field p line (the '..., allow' bug)": {
			policy:   `p, role:foo, organization/apikeys, get, *, allow`,
			errCount: 1,
			errMatch: "expects 4 fields",
		},
		"three-field p line": {
			policy:   `p, role:foo, organization/apikeys, get`,
			errCount: 1,
			errMatch: "expects 4 fields",
		},
		"objects are left to the server": {
			policy: `p, role:foo, workspace/service-accounts, create, *
p, role:foo, organization/service-accounts, update, *`,
		},
		"unknown verb": {
			policy:   `p, role:foo, organization/apikeys, read, *`,
			errCount: 1,
			errMatch: `unknown verb "read"`,
		},
		"predefined role subject (org owner)": {
			policy:   `p, role:organization/owner, organization/apikeys, get, *`,
			errCount: 1,
			errMatch: "predefined role",
		},
		"predefined role subject (workspace admin)": {
			policy:   `p, role:workspace/admin, workspace/instances, get, *`,
			errCount: 1,
			errMatch: "predefined role",
		},
		"one-field g line": {
			policy:   `g, alice`,
			errCount: 1,
			errMatch: "expects 2 fields",
		},
		"unknown directive": {
			policy:   `q, foo, bar`,
			errCount: 1,
			errMatch: `unrecognized directive "q"`,
		},
		"reports all errors": {
			policy: `p, role:foo, applications, read, *
p, role:bar, organization/apikeys, get, *, allow`,
			errCount: 2, // unknown verb on line 1, field-count on line 2
		},
		"empty policy is valid": {
			policy: "",
		},
		"line numbering accounts for blank prefix": {
			policy:   "\n\np, role:foo, organization/apikeys, read, *",
			errCount: 1,
			errMatch: "line 3:",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			errs, warning := validateCustomRolePolicy(tc.policy)
			require.Len(t, errs, tc.errCount, "errs: %v", errs)
			if tc.warnMatch == "" {
				require.Empty(t, warning)
			} else {
				require.Contains(t, warning, tc.warnMatch)
			}
			if tc.errMatch != "" {
				var combined strings.Builder
				for _, e := range errs {
					combined.WriteString(e + "\n")
				}
				require.Contains(t, combined.String(), tc.errMatch)
			}
		})
	}
}

func TestCustomRolePolicyValidatorSeverity(t *testing.T) {
	cases := map[string]struct {
		policy   string
		errors   int
		warnings int
	}{
		"wildcard verbs give one warning": {
			policy: `p, role:foo, organization/apikeys, *, *
p, role:foo, organization/teams, *, *`,
			warnings: 1,
		},
		"unknown verb fails": {
			policy: `p, role:foo, organization/apikeys, read, *`,
			errors: 1,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			resp := &validator.StringResponse{}
			customRolePolicyValidator{}.ValidateString(t.Context(), validator.StringRequest{
				Path:        path.Root("policy"),
				ConfigValue: tftypes.StringValue(tc.policy),
			}, resp)
			require.Equal(t, tc.errors, resp.Diagnostics.ErrorsCount(), "diags: %v", resp.Diagnostics)
			require.Equal(t, tc.warnings, resp.Diagnostics.WarningsCount(), "diags: %v", resp.Diagnostics)
		})
	}
}
