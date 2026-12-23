//go:build !acc

package akp

import (
	"context"
	"maps"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	tftypes "github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/structpb"

	kargov1 "github.com/akuity/api-client-go/pkg/api/gen/kargo/v1"
	orgcv1 "github.com/akuity/api-client-go/pkg/api/gen/organization/v1"
	healthv1 "github.com/akuity/api-client-go/pkg/api/gen/types/status/health/v1"
	reconv1 "github.com/akuity/api-client-go/pkg/api/gen/types/status/reconciliation/v1"
	"github.com/akuity/terraform-provider-akp/akp/types"
)

// mergingKargoClient merges the applied kargo_cm into the stored one, so a key
// missing from the request keeps its previous value.
type mergingKargoClient struct {
	*stubKargoClient
	configMap map[string]any
}

func (c *mergingKargoClient) ApplyKargoInstance(_ context.Context, req *kargov1.ApplyKargoInstanceRequest) (*kargov1.ApplyKargoInstanceResponse, error) {
	data, _ := req.GetKargoConfigmap().AsMap()["data"].(map[string]any)
	maps.Copy(c.configMap, data)
	return &kargov1.ApplyKargoInstanceResponse{}, nil
}

func (c *mergingKargoClient) ExportKargoInstanceStream(context.Context, *kargov1.ExportKargoInstanceStreamRequest) (<-chan *kargov1.ExportKargoInstanceStreamResponse, <-chan error, error) {
	cm, err := structpb.NewStruct(c.configMap)
	if err != nil {
		return nil, nil, err
	}
	respCh := make(chan *kargov1.ExportKargoInstanceStreamResponse, 1)
	respCh <- &kargov1.ExportKargoInstanceStreamResponse{
		Resource: &kargov1.ExportKargoInstanceStreamResponse_KargoConfigmap{KargoConfigmap: cm},
	}
	close(respCh)
	return respCh, make(chan error), nil
}

func kargoCM(kv map[string]string) tftypes.Map {
	elems := make(map[string]attr.Value, len(kv))
	for k, v := range kv {
		elems[k] = tftypes.StringValue(v)
	}
	return tftypes.MapValueMust(tftypes.StringType, elems)
}

func TestKargoConfigMapRemovedKey(t *testing.T) {
	ctx := context.Background()
	instance := &kargov1.KargoInstance{
		Id:                   "kargo-id",
		Name:                 "example",
		WorkspaceId:          "ws-id",
		HealthStatus:         &healthv1.Status{Code: healthv1.StatusCode_STATUS_CODE_HEALTHY},
		ReconciliationStatus: &reconv1.Status{Code: reconv1.StatusCode_STATUS_CODE_SUCCESSFUL},
	}
	cli := &AkpCli{
		OrgId: "org-id",
		KargoCli: &mergingKargoClient{
			stubKargoClient: &stubKargoClient{instance: instance, instances: []*kargov1.KargoInstance{instance}},
			configMap:       map[string]any{"adminAccountEnabled": "true", "adminAccountTokenTtl": "24h"},
		},
		OrgCli: &stubWorkspaceClient{workspaces: []*orgcv1.Workspace{{Id: "ws-id", Name: "default", IsDefault: true}}},
	}

	planned := kargoCM(map[string]string{"adminAccountEnabled": "false"})
	plan := &types.KargoInstance{
		ID:             tftypes.StringValue("kargo-id"),
		Name:           tftypes.StringValue("example"),
		Kargo:          &types.Kargo{},
		KargoConfigMap: planned,
		KargoSecret:    tftypes.MapNull(tftypes.StringType),
		KargoResources: tftypes.MapNull(tftypes.StringType),
	}

	var diags diag.Diagnostics
	state, err := kargoInstanceCreateOrUpdate(ctx, cli, &diags, plan)
	require.False(t, diags.HasError(), "%v", diags)
	require.NoError(t, err)
	require.Equal(t, planned, state.KargoConfigMap, "applied kargo_cm must match the plan")

	// The next refresh reports the key the platform kept. It must not be planned again.
	require.NoError(t, kargoInstanceRead(ctx, cli, &diags, state))
	require.False(t, diags.HasError(), "%v", diags)
	resp := &planmodifier.MapResponse{PlanValue: planned}
	for _, m := range getAKPKargoInstanceAttributes()["kargo_cm"].(schema.MapAttribute).PlanModifiers {
		m.PlanModifyMap(ctx, planmodifier.MapRequest{
			ConfigValue: planned,
			PlanValue:   resp.PlanValue,
			StateValue:  state.KargoConfigMap,
		}, resp)
	}
	require.Equal(t, state.KargoConfigMap, resp.PlanValue, "refreshed kargo_cm must not produce a diff")
}

// Adding oidc_config to an existing instance plans its unset strings as null, because
// UseStateForUnknown copies the null prior state. The platform reports them as "".
func TestKargoOIDCUnsetStringsStayNull(t *testing.T) {
	ctx := context.Background()
	instance := &types.KargoInstance{
		Name: tftypes.StringValue("example"),
		Kargo: &types.Kargo{Spec: types.KargoSpec{
			Version: tftypes.StringValue("v1.7.0"),
			OidcConfig: &types.KargoOidcConfig{
				Enabled:     tftypes.BoolValue(true),
				DexEnabled:  tftypes.BoolValue(false),
				DexConfig:   tftypes.StringNull(),
				IssuerURL:   tftypes.StringValue("https://idp.example.com"),
				ClientID:    tftypes.StringValue("client"),
				CliClientID: tftypes.StringNull(),
			},
		}},
	}
	kargo, err := structpb.NewStruct(map[string]any{
		"spec": map[string]any{
			"version": "v1.7.0",
			"oidcConfig": map[string]any{
				"enabled":     true,
				"dexEnabled":  false,
				"dexConfig":   "",
				"issuerUrl":   "https://idp.example.com",
				"clientId":    "client",
				"cliClientId": "set-elsewhere",
			},
		},
	})
	require.NoError(t, err)

	var diags diag.Diagnostics
	require.NoError(t, instance.Update(ctx, &diags, &kargov1.ExportKargoInstanceResponse{Kargo: kargo}, false, nil))
	require.False(t, diags.HasError(), "%v", diags)

	oidc := instance.Kargo.Spec.OidcConfig
	require.Equal(t, tftypes.StringNull(), oidc.DexConfig)
	require.Equal(t, tftypes.StringValue("client"), oidc.ClientID)
	require.Equal(t, tftypes.StringValue("set-elsewhere"), oidc.CliClientID, "a value set on the platform still surfaces")
}
