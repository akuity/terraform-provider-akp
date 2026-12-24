package akp

import (
	"context"
	"fmt"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	httpctx "github.com/akuity/grpc-gateway-client/pkg/http/context"
	"github.com/akuity/api-client-go/pkg/api/gateway/accesscontrol"
	gwoption "github.com/akuity/api-client-go/pkg/api/gateway/option"
	apikeyv1 "github.com/akuity/api-client-go/pkg/api/gen/apikey/v1"
	argocdv1 "github.com/akuity/api-client-go/pkg/api/gen/argocd/v1"
	kargov1 "github.com/akuity/api-client-go/pkg/api/gen/kargo/v1"
	orgcv1 "github.com/akuity/api-client-go/pkg/api/gen/organization/v1"
	serviceaccountv1 "github.com/akuity/api-client-go/pkg/api/gen/serviceaccount/v1"
	idv1 "github.com/akuity/api-client-go/pkg/api/gen/types/id/v1"
)

var _ provider.Provider = &AkpProvider{}

type AkpProvider struct {
	version string
}

type AkpProviderModel struct {
	ServerUrl           types.String `tfsdk:"server_url"`
	ApiKeyId            types.String `tfsdk:"api_key_id"`
	ApiKeySecret        types.String `tfsdk:"api_key_secret"`
	ServiceAccountToken types.String `tfsdk:"service_account_token"`
	OrganizationName    types.String `tfsdk:"org_name"`
	SkipTLSVerify       types.Bool   `tfsdk:"skip_tls_verify"`
}

type AkpCli struct {
	Cli               argocdv1.ArgoCDServiceGatewayClient
	KargoCli          kargov1.KargoServiceGatewayClient
	Cred              accesscontrol.ClientCredential
	OrgCli            orgcv1.OrganizationServiceGatewayClient
	ApiKeyCli         apikeyv1.APIKeyServiceGatewayClient
	ServiceAccountCli serviceaccountv1.ServiceAccountServiceGatewayClient
	OrgId             string
}

func (p *AkpProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "akp"
	resp.Version = p.version
}

func (p *AkpProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"server_url": schema.StringAttribute{
				MarkdownDescription: "Akuity Platform API URL. Defaults to `https://akuity.cloud`. Use `https://eu.akuity.cloud` for the EU region. You can also set this with the `AKUITY_SERVER_URL` environment variable.",
				Optional:            true,
			},
			"skip_tls_verify": schema.BoolAttribute{
				MarkdownDescription: "Skip TLS Verify. Only use for testing self-hosted version",
				Optional:            true,
			},
			"org_name": schema.StringAttribute{
				MarkdownDescription: "Organization Name",
				Required:            true,
			},
			"api_key_id": schema.StringAttribute{
				MarkdownDescription: "API Key Id. Use environment variable `AKUITY_API_KEY_ID`",
				Optional:            true,
				Sensitive:           true,
			},
			"api_key_secret": schema.StringAttribute{
				MarkdownDescription: "API Key Secret, Use environment variable `AKUITY_API_KEY_SECRET`",
				Optional:            true,
				Sensitive:           true,
			},
			"service_account_token": schema.StringAttribute{
				MarkdownDescription: "Credential minted by the OIDC token exchange for a service account, used instead of an API key. Use environment variable `AKUITY_SERVICE_ACCOUNT_TOKEN`.",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *AkpProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	tflog.Info(ctx, "Configuring Akuity Provider")

	var config AkpProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ServerUrl := os.Getenv("AKUITY_SERVER_URL")
	apiKeyID := os.Getenv("AKUITY_API_KEY_ID")
	apiKeySecret := os.Getenv("AKUITY_API_KEY_SECRET")
	serviceAccountToken := os.Getenv("AKUITY_SERVICE_ACCOUNT_TOKEN")

	skipTLSVerify := config.SkipTLSVerify.ValueBool()
	if ServerUrl == "" {
		ServerUrl = config.ServerUrl.ValueString()
	}
	if apiKeyID == "" {
		apiKeyID = config.ApiKeyId.ValueString()
	}
	if apiKeySecret == "" {
		apiKeySecret = config.ApiKeySecret.ValueString()
	}
	if serviceAccountToken == "" {
		serviceAccountToken = config.ServiceAccountToken.ValueString()
	}
	if ServerUrl == "" {
		ServerUrl = "https://akuity.cloud"
	}

	// An API key pair or a service account credential; the key pair wins when
	// both are set, matching the CLI.
	var cred accesscontrol.ClientCredential
	switch {
	case apiKeyID != "" || apiKeySecret != "":
		if apiKeyID == "" {
			resp.Diagnostics.AddAttributeError(
				path.Root("api_key_id"),
				"Missing Akuity Platform API Key Id",
				"The provider cannot create the Akuity Platform API client as the API key is missing. "+
					"Use the AKUITY_API_KEY_ID environment variable to configure it.",
			)
		}
		if apiKeySecret == "" {
			resp.Diagnostics.AddAttributeError(
				path.Root("api_key_secret"),
				"Missing Akuity Platform API Key Secret",
				"The provider cannot create the Akuity Platform API client as the API key is missing. "+
					"Use the AKUITY_API_KEY_SECRET environment variable to configure it.",
			)
		}
		cred = accesscontrol.NewAPIKeyCredential(apiKeyID, apiKeySecret)
	case serviceAccountToken != "":
		// The gateway routes the credential by its own token type, so it
		// travels exactly like a user's access token.
		cred = accesscontrol.NewUserCredential(serviceAccountToken)
	default:
		resp.Diagnostics.AddError(
			"Missing Akuity Platform credentials",
			"The provider needs either an API key (api_key_id and api_key_secret, or the AKUITY_API_KEY_ID and "+
				"AKUITY_API_KEY_SECRET environment variables) or a service account credential (service_account_token, "+
				"or the AKUITY_SERVICE_ACCOUNT_TOKEN environment variable).",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}
	orgName := config.OrganizationName.ValueString()
	ctx = tflog.SetField(ctx, "server_url", ServerUrl)
	ctx = tflog.SetField(ctx, "skip_tls_verify", skipTLSVerify)
	ctx = tflog.SetField(ctx, "api_key_id", apiKeyID)
	ctx = tflog.SetField(ctx, "org_name", orgName)

	tflog.Debug(ctx, "Getting Organization ID by name")

	// Get Organizaton ID by name
	ctx = httpctx.SetAuthorizationHeader(ctx, cred.Scheme(), cred.Credential())
	gwc := gwoption.NewClient(ServerUrl, skipTLSVerify)
	orgc := orgcv1.NewOrganizationServiceGatewayClient(gwc)

	// The Akuity Platform API sits behind a gateway that intermittently returns
	// 502/503/504 (surfaced by the gateway client as codes.Unavailable). A single
	// blip on this lookup fails provider configuration, and because every akp
	// resource depends on the provider, that aborts the entire plan/apply. Retry
	// the transient case with backoff so a momentary hiccup no longer fails a run.
	res, err := retryWithBackoff(ctx, func(ctx context.Context) (*orgcv1.GetOrganizationResponse, error) {
		return orgc.GetOrganization(ctx, &orgcv1.GetOrganizationRequest{
			Id:     orgName,
			IdType: idv1.Type_NAME,
		})
	}, "get organization by name")
	tflog.Debug(ctx, fmt.Sprintf("Res: %s", res))
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to Create Akuity Platform API Client",
			"An unexpected error occurred when creating the Akuity Platform API client. "+
				"If the error is not clear, please contact the provider developers.\n\n"+
				"Akuity Platform Client Error: "+err.Error(),
		)
		return
	}

	orgID := res.Organization.Id
	tflog.Info(ctx, "Connection successful", map[string]any{"org_id": orgID})

	argoc := argocdv1.NewArgoCDServiceGatewayClient(gwc)
	kargoc := kargov1.NewKargoServiceGatewayClient(gwc)
	orgc = orgcv1.NewOrganizationServiceGatewayClient(gwc)
	apikeyc := apikeyv1.NewAPIKeyServiceGatewayClient(gwc)
	serviceaccountc := serviceaccountv1.NewServiceAccountServiceGatewayClient(gwc)

	akpCli := &AkpCli{
		Cli:               argoc,
		KargoCli:          kargoc,
		Cred:              cred,
		OrgId:             orgID,
		OrgCli:            orgc,
		ApiKeyCli:         apikeyc,
		ServiceAccountCli: serviceaccountc,
	}
	resp.DataSourceData = akpCli
	resp.ResourceData = akpCli
}

func (p *AkpProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewAkpInstanceResource,
		NewAkpInstanceIPAllowListResource,
		NewAkpClusterResource,
		NewAkpKargoInstanceResource,
		NewAkpKargoAgentResource,
		NewAkpKargoDefaultShardAgentResource,
		NewAkpApiKeyResource,
		NewAkpOIDCIssuerResource,
		NewAkpServiceAccountResource,
		NewAkpCustomRoleResource,
		NewAkpWorkspaceResource,
		NewAkpWorkspaceMemberResource,
		NewAkpTeamResource,
		NewAkpSCIMTokenResource,
	}
}

func (p *AkpProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewAkpInstanceDataSource,
		NewAkpClusterDataSource,
		NewAkpClustersDataSource,
		NewAkpKargoDataSource,
		NewAkpKargoAgentDataSource,
		NewAkpKargoAgentsDataSource,
		NewAkpKargoDefaultShardAgentDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &AkpProvider{
			version: version,
		}
	}
}
