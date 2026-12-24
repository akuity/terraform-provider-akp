package types

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	tftypes "github.com/hashicorp/terraform-plugin-framework/types"
	"go.yaml.in/yaml/v3"
	"google.golang.org/protobuf/types/known/structpb"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func FilterMapToPlannedKeys(_ context.Context, diagnostics *diag.Diagnostics, current, planned tftypes.Map) tftypes.Map {
	if planned.IsNull() || planned.IsUnknown() || current.IsNull() || current.IsUnknown() {
		return current
	}

	plannedElems := planned.Elements()
	currentElems := current.Elements()

	filtered := make(map[string]attr.Value, len(plannedElems))
	for k := range plannedElems {
		if v, ok := currentElems[k]; ok {
			filtered[k] = v
		}
	}

	result, d := tftypes.MapValue(tftypes.StringType, filtered)
	diagnostics.Append(d...)
	return result
}

func ToFilteredConfigMapTFModel(ctx context.Context, diagnostics *diag.Diagnostics, data *structpb.Struct, oldCM tftypes.Map) tftypes.Map {
	if data == nil || len(data.AsMap()) == 0 {
		if !oldCM.IsUnknown() && (oldCM.IsNull() || len(oldCM.Elements()) == 0) {
			return oldCM
		}
	}

	oldMap := make(map[string]any, len(oldCM.Elements()))
	for k, v := range oldCM.Elements() {
		oldMap[k] = v
	}

	m := data.AsMap()

	mergedCustomizations := parseMergedResourceCustomizations(m)

	// Only include values which are a part of the original resource map. The reason for doing so is that the API returns
	// a lot of fields which can cause TF to have an inconsistent state. We rely on the backend being able to do the right
	// thing in regard to PATCH requests; we don't actually need to have all the fields which the API returns in the state.
	for k := range oldMap {
		oldValue := oldMap[k]
		oldString, hasOldString := configMapStringValue(oldValue)
		if v, ok := m[k]; ok {
			switch t := v.(type) {
			case string:
				if k == "resource.customizations" {
					if yamlIsSubset(t, oldMap[k]) {
						continue
					}
				}
				if hasOldString && equivalentConfigMapString(k, oldString, t) {
					oldMap[k] = oldValue
					continue
				}
				sortedValue, err := sortJSONString(t)
				if err != nil {
					diagnostics.AddError("Client Error", fmt.Sprintf("Unable to sort JSON keys for key %s. %s", k, err))
					return tftypes.MapNull(tftypes.StringType)
				}
				oldMap[k] = sortedValue
			default:
				oldMap[k] = v
			}
		} else if v, ok := resolveResourceCustomizationKey(k, mergedCustomizations); ok {
			if hasOldString && equivalentConfigMapString(k, oldString, v) {
				oldMap[k] = oldValue
				continue
			}
			oldMap[k] = v
		}
	}

	newData, diag := tftypes.MapValueFrom(ctx, tftypes.StringType, &oldMap)
	diagnostics.Append(diag...)
	return newData
}

func configMapStringValue(val any) (string, bool) {
	switch v := val.(type) {
	case string:
		return v, true
	case tftypes.String:
		if v.IsNull() || v.IsUnknown() {
			return "", false
		}
		return v.ValueString(), true
	default:
		return "", false
	}
}

func equivalentConfigMapString(key, oldValue, newValue string) bool {
	if isAccountCapabilitiesKey(key) {
		return normalizeAccountCapabilities(oldValue) == normalizeAccountCapabilities(newValue)
	}
	if isDeepLinksKey(key) {
		return equivalentDeepLinks(oldValue, newValue)
	}
	if key == "scopes" && equivalentScopes(oldValue, newValue) {
		return true
	}
	if json.Valid([]byte(oldValue)) && json.Valid([]byte(newValue)) {
		sortedOld, err := sortJSONString(oldValue)
		if err != nil {
			return false
		}
		sortedNew, err := sortJSONString(newValue)
		if err != nil {
			return false
		}
		return sortedOld == sortedNew
	}
	return strings.TrimSpace(oldValue) == strings.TrimSpace(newValue)
}

func isDeepLinksKey(key string) bool {
	return strings.HasPrefix(key, "project.links") ||
		strings.HasPrefix(key, "application.links") ||
		strings.HasPrefix(key, "resource.links")
}

type deepLink struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
	IconClass   string `json:"icon.class,omitempty"`
	If          string `json:"if,omitempty"`
}

func parseDeepLinks(value string) ([]deepLink, error) {
	var links []deepLink
	if err := json.Unmarshal([]byte(value), &links); err != nil {
		if err := yaml.Unmarshal([]byte(value), &links); err != nil {
			return nil, err
		}
	}
	return links, nil
}

func equivalentDeepLinks(oldValue, newValue string) bool {
	oldLinks, err := parseDeepLinks(oldValue)
	if err != nil {
		return false
	}
	newLinks, err := parseDeepLinks(newValue)
	if err != nil {
		return false
	}
	return reflect.DeepEqual(oldLinks, newLinks)
}

// equivalentScopes compares the `scopes` list of argocd-rbac-cm, which the API
// returns as block-style YAML whatever style it was written in.
func equivalentScopes(oldValue, newValue string) bool {
	var oldScopes, newScopes []string
	if err := yaml.Unmarshal([]byte(oldValue), &oldScopes); err != nil {
		return false
	}
	if err := yaml.Unmarshal([]byte(newValue), &newScopes); err != nil {
		return false
	}
	return reflect.DeepEqual(oldScopes, newScopes)
}

func isAccountCapabilitiesKey(key string) bool {
	if !strings.HasPrefix(key, "accounts.") || strings.HasSuffix(key, ".enabled") {
		return false
	}
	return strings.Count(key, ".") == 1
}

func normalizeAccountCapabilities(value string) string {
	capabilities := strings.Split(value, ",")
	normalized := make([]string, 0, len(capabilities))
	for _, capability := range capabilities {
		capability = strings.TrimSpace(capability)
		if capability == "" {
			continue
		}
		normalized = append(normalized, capability)
	}
	sort.Strings(normalized)
	return strings.Join(normalized, ",")
}

func ToDataSourceConfigMapTFModel(ctx context.Context, diagnostics *diag.Diagnostics, data *structpb.Struct, oldCM tftypes.Map) tftypes.Map {
	if data == nil || len(data.AsMap()) == 0 {
		return ToFilteredConfigMapTFModel(ctx, diagnostics, data, oldCM)
	}
	if oldCM.IsUnknown() || oldCM.IsNull() || len(oldCM.Elements()) == 0 {
		return ToConfigMapTFModel(ctx, diagnostics, data, oldCM)
	}
	return ToFilteredConfigMapTFModel(ctx, diagnostics, data, oldCM)
}

func parseMergedResourceCustomizations(apiMap map[string]any) map[string]string {
	result := make(map[string]string)

	raw, ok := apiMap["resource.customizations"]
	if !ok {
		return result
	}
	yamlStr, ok := raw.(string)
	if !ok {
		return result
	}

	var customizations map[string]map[string]any
	if err := yaml.Unmarshal([]byte(yamlStr), &customizations); err != nil {
		return result
	}

	for groupKind, fields := range customizations {
		flatGroupKind := strings.ReplaceAll(groupKind, "/", "_")
		for fieldName, fieldValue := range fields {
			var valueStr string
			switch v := fieldValue.(type) {
			case string:
				valueStr = strings.TrimSpace(v)
			default:
				data, err := marshalYAML(v)
				if err != nil {
					continue
				}
				valueStr = strings.TrimSpace(string(data))
			}
			key := fmt.Sprintf("resource.customizations.%s.%s", fieldName, flatGroupKind)
			result[key] = valueStr
		}
	}

	return result
}

// marshalYAML encodes with the 2-space, compact-sequence style kustomize uses,
// so values round-trip byte-for-byte against the API's YAML.
func marshalYAML(in any) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	enc.CompactSeqIndent()
	if err := enc.Encode(in); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func yamlIsSubset(sub, super any) bool {
	subStr, ok := toYAMLString(sub)
	if !ok {
		return false
	}
	superStr, ok := toYAMLString(super)
	if !ok {
		return false
	}

	var subMap, superMap map[string]any
	if err := yaml.Unmarshal([]byte(subStr), &subMap); err != nil {
		return false
	}
	if err := yaml.Unmarshal([]byte(superStr), &superMap); err != nil {
		return false
	}

	for k, subVal := range subMap {
		superVal, exists := superMap[k]
		if !exists {
			return false
		}
		if !reflect.DeepEqual(subVal, superVal) {
			return false
		}
	}
	return true
}

func toYAMLString(val any) (string, bool) {
	switch v := val.(type) {
	case string:
		return v, true
	case tftypes.String:
		if v.IsNull() || v.IsUnknown() {
			return "", false
		}
		return v.ValueString(), true
	default:
		return "", false
	}
}

func resolveResourceCustomizationKey(key string, mergedCustomizations map[string]string) (string, bool) {
	if !strings.HasPrefix(key, "resource.customizations.") {
		return "", false
	}
	v, ok := mergedCustomizations[key]
	return v, ok
}

func ToConfigMapTFModel(ctx context.Context, diagnostics *diag.Diagnostics, data *structpb.Struct, oldCM tftypes.Map) tftypes.Map {
	if data == nil || len(data.AsMap()) == 0 {
		if !oldCM.IsUnknown() && (oldCM.IsNull() || len(oldCM.Elements()) == 0) {
			return oldCM
		}
	}
	var oldElems map[string]attr.Value
	if !oldCM.IsNull() && !oldCM.IsUnknown() {
		oldElems = oldCM.Elements()
	}

	// When the combined `resource.customizations` from the API is preserved as the
	// planned YAML below, the server also returned each non-wildcard entry as a separate
	// `resource.customizations.<field>.<group_kind>` key. Those become duplicates of the
	// preserved combined form, so collect their group/kinds here and strip the matching
	// individual keys from the API map — otherwise ToConfigMapAPIModel sends both forms
	// and the portal rejects with "duplicate resources not allowed". We only strip when
	// preservation actually fires (yamlIsSubset); if the API combined wins, the individual
	// keys are the only place those group/kinds live and must be kept.
	//
	// The strip is unconditional with respect to oldCM: states populated by earlier
	// provider versions can already contain the individual keys alongside the combined
	// form, and leaving them in (because they happen to be in oldElems) carries the
	// duplicate forward via SuppressNonConfigKeys and breaks the next apply. There is
	// no realistic case where a user wants both forms in state — the portal rejects it.
	var coveredGroupKinds map[string]bool
	if oldCombined, ok := oldElems["resource.customizations"]; ok {
		if apiCombined, ok := data.AsMap()["resource.customizations"].(string); ok {
			if oldStr, ok := configMapStringValue(oldCombined); ok && yamlIsSubset(apiCombined, oldStr) {
				coveredGroupKinds = groupKindsFromCombinedCustomizations(oldCombined)
			}
		}
	}

	m := data.AsMap()
	for k, v := range m {
		if len(coveredGroupKinds) > 0 && k != "resource.customizations" {
			if gk, ok := groupKindSuffix(k); ok && coveredGroupKinds[gk] {
				delete(m, k)
				continue
			}
		}
		switch t := v.(type) {
		case string:
			// The portal API parses `resource.customizations` YAML into typed structs and
			// re-serializes on export, which can drop optional quoting (e.g. `'somecompany.net/*'`
			// becomes `somecompany.net/*`). When the round-tripped YAML is semantically equivalent
			// to the planned value, preserve the planned value verbatim so Terraform doesn't
			// flag an inconsistent-result on apply. The pre-loop block above relies on this
			// branch firing to keep the strip and preservation in sync.
			if oldStr, ok := configMapStringValue(oldElems[k]); ok {
				if (k == "resource.customizations" && yamlIsSubset(t, oldStr)) || equivalentConfigMapString(k, oldStr, t) {
					m[k] = oldStr
					continue
				}
			}
			sortedValue, err := sortJSONString(t)
			if err != nil {
				diagnostics.AddError("Client Error", fmt.Sprintf("Unable to sort JSON keys for key %s. %s", k, err))
				return tftypes.MapNull(tftypes.StringType)
			}
			m[k] = sortedValue
		default:
			m[k] = v
		}
	}

	newData, diag := tftypes.MapValueFrom(ctx, tftypes.StringType, &m)
	diagnostics.Append(diag...)
	return newData
}

// groupKindsFromCombinedCustomizations parses a combined `resource.customizations` YAML
// value and returns the set of `<group>_<kind>` identifiers it contains (the same suffix
// used by individual `resource.customizations.<field>.<group>_<kind>` keys).
func groupKindsFromCombinedCustomizations(combined attr.Value) map[string]bool {
	s, ok := configMapStringValue(combined)
	if !ok || s == "" {
		return nil
	}
	var customizations map[string]any
	if err := yaml.Unmarshal([]byte(s), &customizations); err != nil {
		return nil
	}
	result := make(map[string]bool, len(customizations))
	for gk := range customizations {
		result[strings.ReplaceAll(gk, "/", "_")] = true
	}
	return result
}

// groupKindSuffix extracts the `<group>_<kind>` suffix from individual customization keys
// like `resource.customizations.health.somecompany.net_Aurora`. Returns false for the combined
// key or any non-matching key.
func groupKindSuffix(key string) (string, bool) {
	const prefix = "resource.customizations."
	rest, ok := strings.CutPrefix(key, prefix)
	if !ok {
		return "", false
	}
	idx := strings.Index(rest, ".")
	if idx < 0 {
		return "", false
	}
	return rest[idx+1:], true
}

func ToConfigMapAPIModel(ctx context.Context, diagnostics *diag.Diagnostics, name string, m tftypes.Map) *v1.ConfigMap {
	var data map[string]string
	diagnostics.Append(m.ElementsAs(ctx, &data, true)...)
	for k, v := range data {
		if json.Valid([]byte(v)) {
			sortedValue, err := sortJSONString(v)
			if err != nil {
				diagnostics.AddError("Client Error", fmt.Sprintf("Unable to sort JSON keys for key %s. %s", k, err))
				return nil
			}
			data[k] = sortedValue
		}
	}
	return &v1.ConfigMap{
		TypeMeta: metav1.TypeMeta{
			Kind:       "ConfigMap",
			APIVersion: "v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
		},
		Data: data,
	}
}

// sortJSONString canonicalises a JSON object or array; encoding/json emits map
// keys in sorted order, so a round trip is all it takes.
func sortJSONString(jsonStr string) (string, error) {
	if !json.Valid([]byte(jsonStr)) {
		return jsonStr, nil
	}
	var data any
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return "", err
	}
	switch data.(type) {
	case map[string]any, []any:
	default:
		return jsonStr, nil
	}
	sortedJSON, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return string(sortedJSON), nil
}
