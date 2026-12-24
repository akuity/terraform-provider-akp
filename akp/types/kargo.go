// This is an auto-generated file. DO NOT EDIT
/*
Copyright 2025 Akuity, Inc.
*/

package types

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type Kargo struct {
	Spec KargoSpec `tfsdk:"spec"`
}

type KargoSpec struct {
	Description       types.String      `tfsdk:"description"`
	Version           types.String      `tfsdk:"version"`
	Shard             types.String      `tfsdk:"shard"`
	KargoInstanceSpec KargoInstanceSpec `tfsdk:"kargo_instance_spec"`
	Fqdn              types.String      `tfsdk:"fqdn"`
	Subdomain         types.String      `tfsdk:"subdomain"`
	OidcConfig        *KargoOidcConfig  `tfsdk:"oidc_config"`
}

type KargoPredefinedAccountClaimValue struct {
	Values []types.String `tfsdk:"values"`
}

type KargoPredefinedAccountData struct {
	Claims types.Map `tfsdk:"claims"`
}

type KargoOidcConfig struct {
	Enabled               types.Bool                  `tfsdk:"enabled"`
	DexEnabled            types.Bool                  `tfsdk:"dex_enabled"`
	DexConfig             types.String                `tfsdk:"dex_config"`
	DexConfigSecret       types.Map                   `tfsdk:"dex_config_secret"`
	IssuerURL             types.String                `tfsdk:"issuer_url"`
	ClientID              types.String                `tfsdk:"client_id"`
	CliClientID           types.String                `tfsdk:"cli_client_id"`
	AdminAccount          *KargoPredefinedAccountData `tfsdk:"admin_account"`
	ViewerAccount         *KargoPredefinedAccountData `tfsdk:"viewer_account"`
	AdditionalScopes      []types.String              `tfsdk:"additional_scopes"`
	UserAccount           *KargoPredefinedAccountData `tfsdk:"user_account"`
	ProjectCreatorAccount *KargoPredefinedAccountData `tfsdk:"project_creator_account"`
}

type Value struct {
	Value types.String `tfsdk:"value"`
}

type KargoIPAllowListEntry struct {
	Ip          types.String `tfsdk:"ip"`
	Description types.String `tfsdk:"description"`
}

type KargoAgentCustomization struct {
	AutoUpgradeDisabled types.Bool             `tfsdk:"auto_upgrade_disabled"`
	Kustomization       types.String           `tfsdk:"kustomization"`
	Connectivity        types.String           `tfsdk:"connectivity"`
	CustomCaBundle      types.String           `tfsdk:"custom_ca_bundle"`
	Size                types.String           `tfsdk:"size"`
	AutoscalerConfig    *KargoAutoscalerConfig `tfsdk:"autoscaler_config"`
}

type KargoInstanceSpec struct {
	BackendIpAllowListEnabled    types.Bool               `tfsdk:"backend_ip_allow_list_enabled"`
	IpAllowList                  []*KargoIPAllowListEntry `tfsdk:"ip_allow_list"`
	AgentCustomizationDefaults   *KargoAgentCustomization `tfsdk:"agent_customization_defaults"`
	GlobalCredentialsNs          []types.String           `tfsdk:"global_credentials_ns"`
	GlobalServiceAccountNs       []types.String           `tfsdk:"global_service_account_ns"`
	AkuityIntelligence           *AkuityIntelligence      `tfsdk:"akuity_intelligence"`
	GcConfig                     *GarbageCollectorConfig  `tfsdk:"gc_config"`
	PromoControllerEnabled       types.Bool               `tfsdk:"promo_controller_enabled"`
	Secrets                      *SecretsManagementConfig `tfsdk:"secrets"`
	ArgocdUi                     *KargoArgoCDUIConfig     `tfsdk:"argocd_ui"`
	TerminationProtectionEnabled types.Bool               `tfsdk:"termination_protection_enabled"`
	TerminationProtectionNotes   types.String             `tfsdk:"termination_protection_notes"`
	Connectivity                 types.String             `tfsdk:"connectivity"`
	McpServer                    *MCPServerConfig         `tfsdk:"mcp_server"`
	PinnedAgentVersion           types.String             `tfsdk:"pinned_agent_version"`
	LogExport                    *LogExportConfig         `tfsdk:"log_export"`
}

type KargoArgoCDUIConfig struct {
	IdpGroupsMapping types.Bool `tfsdk:"idp_groups_mapping"`
}

type AkuityIntelligence struct {
	AiSupportEngineerEnabled types.Bool     `tfsdk:"ai_support_engineer_enabled"`
	Enabled                  types.Bool     `tfsdk:"enabled"`
	AllowedUsernames         []types.String `tfsdk:"allowed_usernames"`
	AllowedGroups            []types.String `tfsdk:"allowed_groups"`
	ModelVersion             types.String   `tfsdk:"model_version"`
}

type GarbageCollectorConfig struct {
	MaxRetainedFreight      types.Int64 `tfsdk:"max_retained_freight"`
	MaxRetainedPromotions   types.Int64 `tfsdk:"max_retained_promotions"`
	MinFreightDeletionAge   types.Int64 `tfsdk:"min_freight_deletion_age"`
	MinPromotionDeletionAge types.Int64 `tfsdk:"min_promotion_deletion_age"`
}
