package types

import (
	"testing"

	tftypes "github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestKargoGlobalNamespacesReachAPIRequest(t *testing.T) {
	testCases := map[string]struct {
		list []tftypes.String
		want any
	}{
		"removed list is sent as empty so the merge patch clears it": {
			list: nil,
			want: []any{},
		},
		"explicit empty list is sent as empty": {
			list: []tftypes.String{},
			want: []any{},
		},
		"entries are transmitted": {
			list: []tftypes.String{tftypes.StringValue("akuity")},
			want: []any{"akuity"},
		},
	}

	fields := map[string]func(*KargoInstanceSpec, []tftypes.String){
		"globalCredentialsNs":    func(s *KargoInstanceSpec, l []tftypes.String) { s.GlobalCredentialsNs = l },
		"globalServiceAccountNs": func(s *KargoInstanceSpec, l []tftypes.String) { s.GlobalServiceAccountNs = l },
	}

	for field, set := range fields {
		for name, tc := range testCases {
			t.Run(field+"/"+name, func(t *testing.T) {
				kargo := &Kargo{}
				set(&kargo.Spec.KargoInstanceSpec, tc.list)
				spec := kargoSpecMap(t, kargo)
				instanceSpec, ok := spec["kargoInstanceSpec"].(map[string]any)
				require.True(t, ok, "converted spec has no kargoInstanceSpec object: %#v", spec)
				got, ok := instanceSpec[field]
				require.True(t, ok, "%s missing from kargoInstanceSpec: %#v", field, instanceSpec)
				require.Equal(t, tc.want, got)
			})
		}
	}
}
