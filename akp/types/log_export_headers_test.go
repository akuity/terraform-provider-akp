package types

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	tftypes "github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

// The platform never returns the log export headers, so refresh must keep the
// configured ones while still taking everything else from the API.
func TestBuildStateFromAPI_LogExportHeadersKeepPlan(t *testing.T) {
	headers := tftypes.MapValueMust(tftypes.StringType, map[string]attr.Value{"authorization": tftypes.StringValue("Bearer secret")})
	logExport := func() *LogExportConfig {
		return &LogExportConfig{
			Enabled: tftypes.BoolValue(true),
			Destination: &LogExportDestination{Otlp: &LogExportOTLP{
				Endpoint: tftypes.StringValue("https://collector.example.com:4317"),
				Protocol: tftypes.StringValue("grpc"),
				Headers:  headers,
			}},
		}
	}
	exported := map[string]any{
		"enabled":    true,
		"components": nil,
		"destination": map[string]any{"otlp": map[string]any{
			"endpoint": "https://moved.example.com:4317",
			"protocol": "http",
		}},
	}

	t.Run("argocd", func(t *testing.T) {
		plan := &ArgoCD{Spec: ArgoCDSpec{InstanceSpec: InstanceSpec{LogExport: logExport()}}}
		state := DeepCopy(plan)
		apiMap := map[string]any{"spec": map[string]any{"instanceSpec": map[string]any{"logExport": exported}}}

		var diags diag.Diagnostics
		diags.Append(BuildStateFromAPI(context.Background(), apiMap, state, plan, ReverseOverridesMap, ReverseRenamesMap, "argocd")...)
		require.False(t, diags.HasError(), diags)
		otlp := state.Spec.InstanceSpec.LogExport.Destination.Otlp
		require.True(t, headers.Equal(otlp.Headers), "headers must come from the plan")
		require.Equal(t, "https://moved.example.com:4317", otlp.Endpoint.ValueString(), "a change made outside Terraform must show as drift")
		require.Equal(t, "http", otlp.Protocol.ValueString())
	})

	t.Run("kargo", func(t *testing.T) {
		plan := &Kargo{Spec: KargoSpec{KargoInstanceSpec: KargoInstanceSpec{LogExport: logExport()}}}
		state := DeepCopy(plan)
		apiMap := map[string]any{"spec": map[string]any{"kargoInstanceSpec": map[string]any{"logExport": exported}}}

		var diags diag.Diagnostics
		diags.Append(BuildStateFromAPI(context.Background(), apiMap, state, plan, KargoReverseOverridesMap, KargoReverseRenamesMap, "kargo")...)
		require.False(t, diags.HasError(), diags)
		otlp := state.Spec.KargoInstanceSpec.LogExport.Destination.Otlp
		require.True(t, headers.Equal(otlp.Headers), "headers must come from the plan")
		require.Equal(t, "https://moved.example.com:4317", otlp.Endpoint.ValueString())
	})
}
