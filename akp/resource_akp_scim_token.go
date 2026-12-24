package akp

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tftypes "github.com/hashicorp/terraform-plugin-framework/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	orgcv1 "github.com/akuity/api-client-go/pkg/api/gen/organization/v1"
	"github.com/akuity/terraform-provider-akp/akp/types"
)

func NewAkpSCIMTokenResource() resource.Resource {
	return &GenericResource[types.SCIMToken]{
		TypeNameSuffix:  "scim_token",
		SchemaFunc:      scimTokenSchema,
		CreateFunc:      scimTokenCreate,
		ReadFunc:        scimTokenRead,
		UpdateFunc:      scimTokenUpdate,
		DeleteFunc:      scimTokenDelete,
		ImportStateFunc: importSplitID("id"),
	}
}

// scimTokenCreate is not retried: the request is not idempotent, and a retry
// after a lost response would leave a second token nothing in state refers to.
func scimTokenCreate(ctx context.Context, cli *AkpCli, _ *diag.Diagnostics, plan *types.SCIMToken) (*types.SCIMToken, error) {
	req := &orgcv1.CreateSCIMTokenRequest{
		OrganizationId: cli.OrgId,
		Description:    plan.Description.ValueString(),
	}
	if !plan.ExpireInDays.IsNull() && !plan.ExpireInDays.IsUnknown() {
		req.ExpireInDays = new(uint32(plan.ExpireInDays.ValueInt64()))
	}
	// Only the list returns the endpoint. It is read first, so that a failure
	// here cannot leave a created token out of state.
	_, endpoint, err := listSCIMTokens(ctx, cli)
	if err != nil {
		return nil, fmt.Errorf("unable to read the SCIM endpoint: %w", err)
	}
	resp, err := cli.OrgCli.CreateSCIMToken(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("unable to create SCIM token: %w", err)
	}
	applySCIMTokenResponse(plan, resp.GetToken(), resp.GetSecret(), endpoint)
	return plan, nil
}

func scimTokenRead(ctx context.Context, cli *AkpCli, _ *diag.Diagnostics, data *types.SCIMToken) error {
	tokens, endpoint, err := listSCIMTokens(ctx, cli)
	if err != nil {
		return err
	}
	token := findSCIMToken(tokens, data.ID.ValueString())
	if token == nil {
		return status.Error(codes.NotFound, "SCIM token not found")
	}
	applySCIMTokenResponse(data, token, "", endpoint)
	return nil
}

// scimTokenUpdate is unreachable while every configurable attribute requires
// replacement; the framework still needs an update function.
func scimTokenUpdate(_ context.Context, _ *AkpCli, _ *diag.Diagnostics, _ *types.SCIMToken) (*types.SCIMToken, error) {
	return nil, fmt.Errorf("a SCIM token cannot be updated in place")
}

func scimTokenDelete(ctx context.Context, cli *AkpCli, _ *diag.Diagnostics, state *types.SCIMToken) error {
	_, err := retryWithBackoff(ctx, func(ctx context.Context) (*orgcv1.DeleteSCIMTokenResponse, error) {
		resp, err := cli.OrgCli.DeleteSCIMToken(ctx, &orgcv1.DeleteSCIMTokenRequest{
			OrganizationId: cli.OrgId,
			Id:             state.ID.ValueString(),
		})
		if isGoneErr(err) {
			return resp, nil
		}
		return resp, err
	}, "DeleteSCIMToken")
	if err != nil {
		return fmt.Errorf("unable to delete SCIM token: %w", err)
	}
	return nil
}

func listSCIMTokens(ctx context.Context, cli *AkpCli) ([]*orgcv1.SCIMToken, string, error) {
	resp, err := retryWithBackoff(ctx, func(ctx context.Context) (*orgcv1.ListSCIMTokensResponse, error) {
		return cli.OrgCli.ListSCIMTokens(ctx, &orgcv1.ListSCIMTokensRequest{OrganizationId: cli.OrgId})
	}, "ListSCIMTokens")
	if err != nil {
		return nil, "", err
	}
	return resp.GetTokens(), resp.GetEndpoint(), nil
}

func findSCIMToken(tokens []*orgcv1.SCIMToken, id string) *orgcv1.SCIMToken {
	i := slices.IndexFunc(tokens, func(t *orgcv1.SCIMToken) bool { return t.GetId() == id })
	if i < 0 {
		return nil
	}
	return tokens[i]
}

// applySCIMTokenResponse copies the server's view into data. secret is empty
// except on create; then the one in state is kept, or set to "" when there is
// none (an import), so the computed attribute is never left unknown.
func applySCIMTokenResponse(data *types.SCIMToken, token *orgcv1.SCIMToken, secret, endpoint string) {
	data.ID = tftypes.StringValue(token.GetId())
	data.Description = tftypes.StringValue(token.GetDescription())
	data.Endpoint = tftypes.StringValue(endpoint)
	data.CreateTime = tftypes.StringValue(token.GetCreateTime().AsTime().Format(time.RFC3339))
	data.ExpireTime = tftypes.StringValue("")
	if token.ExpireTime != nil {
		data.ExpireTime = tftypes.StringValue(token.GetExpireTime().AsTime().Format(time.RFC3339))
		// An import has only the expiry to go by. Without this the first plan
		// would replace, and so revoke, a token whose config sets the lifetime.
		if data.ExpireInDays.IsNull() {
			lifetime := token.GetExpireTime().AsTime().Sub(token.GetCreateTime().AsTime())
			days := int64(lifetime.Round(24*time.Hour) / (24 * time.Hour))
			if days > 0 {
				data.ExpireInDays = tftypes.Int64Value(days)
			}
		}
	}
	if secret != "" {
		data.Secret = tftypes.StringValue(secret)
	} else if data.Secret.IsUnknown() || data.Secret.IsNull() {
		data.Secret = tftypes.StringValue("")
	}
}
