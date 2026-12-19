// This is an auto-generated file. DO NOT EDIT
/*
Copyright 2023 Akuity, Inc.
*/

package types

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ArgoCD struct {
	Spec ArgoCDSpec `tfsdk:"spec"`
}

type MCPServerConfig struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

type LogExportConfig struct {
	Enabled     types.Bool            `tfsdk:"enabled"`
	Components  []types.String        `tfsdk:"components"`
	Destination *LogExportDestination `tfsdk:"destination"`
}

type LogExportDestination struct {
	Otlp *LogExportOTLP `tfsdk:"otlp"`
}

type LogExportOTLP struct {
	Endpoint types.String `tfsdk:"endpoint"`
	Protocol types.String `tfsdk:"protocol"`
	Headers  types.Map    `tfsdk:"headers"`
}

type ArgoCDSpec struct {
	Description  types.String `tfsdk:"description"`
	Version      types.String `tfsdk:"version"`
	Shard        types.String `tfsdk:"shard"`
	InstanceSpec InstanceSpec `tfsdk:"instance_spec"`
}

type ArgoCDExtensionInstallEntry struct {
	Id      types.String `tfsdk:"id"`
	Version types.String `tfsdk:"version"`
}

type ClusterCustomization struct {
	AutoUpgradeDisabled   types.Bool        `tfsdk:"auto_upgrade_disabled"`
	Kustomization         types.String      `tfsdk:"kustomization"`
	AppReplication        types.Bool        `tfsdk:"app_replication"`
	RedisTunneling        types.Bool        `tfsdk:"redis_tunneling"`
	ServerSideDiffEnabled types.Bool        `tfsdk:"server_side_diff_enabled"`
	Connectivity          types.String      `tfsdk:"connectivity"`
	CustomCaBundle        types.String      `tfsdk:"custom_ca_bundle"`
	Size                  types.String      `tfsdk:"size"`
	AutoscalerConfig      *AutoScalerConfig `tfsdk:"autoscaler_config"`
}

type AppsetPolicy struct {
	Policy         types.String `tfsdk:"policy"`
	OverridePolicy types.Bool   `tfsdk:"override_policy"`
}

type AgentPermissionsRule struct {
	ApiGroups []types.String `tfsdk:"api_groups"`
	Resources []types.String `tfsdk:"resources"`
	Verbs     []types.String `tfsdk:"verbs"`
}

type CrossplaneExtensionResource struct {
	Group types.String `tfsdk:"group"`
}

type CrossplaneExtension struct {
	Resources []*CrossplaneExtensionResource `tfsdk:"resources"`
}

type AkuityIntelligenceExtension struct {
	Enabled                  types.Bool     `tfsdk:"enabled"`
	AllowedUsernames         []types.String `tfsdk:"allowed_usernames"`
	AllowedGroups            []types.String `tfsdk:"allowed_groups"`
	AiSupportEngineerEnabled types.Bool     `tfsdk:"ai_support_engineer_enabled"`
}

type ClusterAddonsExtension struct {
	Enabled          types.Bool     `tfsdk:"enabled"`
	AllowedUsernames []types.String `tfsdk:"allowed_usernames"`
	AllowedGroups    []types.String `tfsdk:"allowed_groups"`
}

type TargetSelector struct {
	ArgocdApplications []types.String `tfsdk:"argocd_applications"`
	K8SNamespaces      []types.String `tfsdk:"k8s_namespaces"`
	Clusters           []types.String `tfsdk:"clusters"`
	DegradedFor        types.String   `tfsdk:"degraded_for"`
}

type Runbook struct {
	Name              types.String    `tfsdk:"name"`
	Content           types.String    `tfsdk:"content"`
	AppliedTo         *TargetSelector `tfsdk:"applied_to"`
	SlackChannelNames []types.String  `tfsdk:"slack_channel_names"`
}

type IncidentWebhookConfig struct {
	Name                           types.String `tfsdk:"name"`
	DescriptionPath                types.String `tfsdk:"description_path"`
	ClusterPath                    types.String `tfsdk:"cluster_path"`
	K8SNamespacePath               types.String `tfsdk:"k8s_namespace_path"`
	ArgocdApplicationNamePath      types.String `tfsdk:"argocd_application_name_path"`
	ArgocdApplicationNamespacePath types.String `tfsdk:"argocd_application_namespace_path"`
	TitlePath                      types.String `tfsdk:"title_path"`
}

type IncidentsGroupingConfig struct {
	K8SNamespaces          []types.String `tfsdk:"k8s_namespaces"`
	ArgocdApplicationNames []types.String `tfsdk:"argocd_application_names"`
}

type IncidentInvestigationApprovalScope struct {
	ArgocdApplications      []types.String `tfsdk:"argocd_applications"`
	K8SNamespaces           []types.String `tfsdk:"k8s_namespaces"`
	Clusters                []types.String `tfsdk:"clusters"`
	ConsecutiveAutoClosures types.Int64    `tfsdk:"consecutive_auto_closures"`
}

type IncidentInvestigationApprovalConfig struct {
	Scopes []*IncidentInvestigationApprovalScope `tfsdk:"scopes"`
}

type IncidentsConfig struct {
	Triggers              []*TargetSelector                    `tfsdk:"triggers"`
	Webhooks              []*IncidentWebhookConfig             `tfsdk:"webhooks"`
	Grouping              *IncidentsGroupingConfig             `tfsdk:"grouping"`
	InvestigationApproval *IncidentInvestigationApprovalConfig `tfsdk:"investigation_approval"`
}

type RunbookRepo struct {
	RepoUrl    types.String `tfsdk:"repo_url"`
	Revision   types.String `tfsdk:"revision"`
	Path       types.String `tfsdk:"path"`
	AppliedFor types.Map    `tfsdk:"applied_for"`
}

type AIConfig struct {
	Runbooks                          []*Runbook       `tfsdk:"runbooks"`
	Incidents                         *IncidentsConfig `tfsdk:"incidents"`
	ArgocdSlackService                types.String     `tfsdk:"argocd_slack_service"`
	ArgocdSlackChannels               []types.String   `tfsdk:"argocd_slack_channels"`
	RunbookRepos                      []*RunbookRepo   `tfsdk:"runbook_repos"`
	InheritArgocdSubscriptionTriggers []types.String   `tfsdk:"inherit_argocd_subscription_triggers"`
}

type AdditionalAttributeRule struct {
	Group       types.String   `tfsdk:"group"`
	Kind        types.String   `tfsdk:"kind"`
	Annotations []types.String `tfsdk:"annotations"`
	Labels      []types.String `tfsdk:"labels"`
	Namespace   types.String   `tfsdk:"namespace"`
}

type KubeVisionConfig struct {
	CveScanConfig        *CveScanConfig             `tfsdk:"cve_scan_config"`
	AiConfig             *AIConfig                  `tfsdk:"ai_config"`
	AdditionalAttributes []*AdditionalAttributeRule `tfsdk:"additional_attributes"`
}

type AppInAnyNamespaceConfig struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

type CveScanConfig struct {
	ScanEnabled    types.Bool   `tfsdk:"scan_enabled"`
	RescanInterval types.String `tfsdk:"rescan_interval"`
}

type ObjectSelector struct {
	MatchLabels      types.Map                   `tfsdk:"match_labels"`
	MatchExpressions []*LabelSelectorRequirement `tfsdk:"match_expressions"`
}

type LabelSelectorRequirement struct {
	Key      types.String   `tfsdk:"key"`
	Operator types.String   `tfsdk:"operator"`
	Values   []types.String `tfsdk:"values"`
}

type ClusterSecretMapping struct {
	Clusters *ObjectSelector `tfsdk:"clusters"`
	Secrets  *ObjectSelector `tfsdk:"secrets"`
}

type SecretsManagementConfig struct {
	Sources []*ClusterSecretMapping `tfsdk:"sources"`
}

type ApplicationSetExtension struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

type ConfigManagementToolVersions struct {
	DefaultVersion     types.String   `tfsdk:"default_version"`
	AdditionalVersions []types.String `tfsdk:"additional_versions"`
}

type ManifestGeneration struct {
	Kustomize *ConfigManagementToolVersions `tfsdk:"kustomize"`
}

type InstanceSpec struct {
	Subdomain                       types.String                   `tfsdk:"subdomain"`
	DeclarativeManagementEnabled    types.Bool                     `tfsdk:"declarative_management_enabled"`
	Extensions                      []*ArgoCDExtensionInstallEntry `tfsdk:"extensions"`
	ClusterCustomizationDefaults    types.Object                   `tfsdk:"cluster_customization_defaults"`
	ImageUpdaterEnabled             types.Bool                     `tfsdk:"image_updater_enabled"`
	BackendIpAllowListEnabled       types.Bool                     `tfsdk:"backend_ip_allow_list_enabled"`
	RepoServerDelegate              *RepoServerDelegate            `tfsdk:"repo_server_delegate"`
	AuditExtensionEnabled           types.Bool                     `tfsdk:"audit_extension_enabled"`
	SyncHistoryExtensionEnabled     types.Bool                     `tfsdk:"sync_history_extension_enabled"`
	CrossplaneExtension             *CrossplaneExtension           `tfsdk:"crossplane_extension"`
	ImageUpdaterDelegate            *ImageUpdaterDelegate          `tfsdk:"image_updater_delegate"`
	AppSetDelegate                  *AppSetDelegate                `tfsdk:"app_set_delegate"`
	AppsetPolicy                    types.Object                   `tfsdk:"appset_policy"`
	HostAliases                     []*HostAliases                 `tfsdk:"host_aliases"`
	AgentPermissionsRules           []*AgentPermissionsRule        `tfsdk:"agent_permissions_rules"`
	Fqdn                            types.String                   `tfsdk:"fqdn"`
	MultiClusterK8SDashboardEnabled types.Bool                     `tfsdk:"multi_cluster_k8s_dashboard_enabled"`
	AkuityIntelligenceExtension     *AkuityIntelligenceExtension   `tfsdk:"akuity_intelligence_extension"`
	KubeVisionConfig                *KubeVisionConfig              `tfsdk:"kube_vision_config"`
	AppInAnyNamespaceConfig         *AppInAnyNamespaceConfig       `tfsdk:"app_in_any_namespace_config"`
	Secrets                         *SecretsManagementConfig       `tfsdk:"secrets"`
	AppsetPlugins                   []*AppsetPlugins               `tfsdk:"appset_plugins"`
	ApplicationSetExtension         *ApplicationSetExtension       `tfsdk:"application_set_extension"`
	MetricsIngressUsername          types.String                   `tfsdk:"metrics_ingress_username"`
	MetricsIngressPasswordHash      types.String                   `tfsdk:"metrics_ingress_password_hash"`
	PrivilegedNotificationCluster   types.String                   `tfsdk:"privileged_notification_cluster"`
	ClusterAddonsExtension          *ClusterAddonsExtension        `tfsdk:"cluster_addons_extension"`
	ManifestGeneration              *ManifestGeneration            `tfsdk:"manifest_generation"`
	PreferControlPlaneRepoServer    types.Bool                     `tfsdk:"prefer_control_plane_repo_server"`
	TerminationProtectionEnabled    types.Bool                     `tfsdk:"termination_protection_enabled"`
	TerminationProtectionNotes      types.String                   `tfsdk:"termination_protection_notes"`
	Connectivity                    types.String                   `tfsdk:"connectivity"`
	McpServer                       *MCPServerConfig               `tfsdk:"mcp_server"`
	AppsetNewGitFileGlobbingEnabled types.Bool                     `tfsdk:"appset_new_git_file_globbing_enabled"`
	PinnedAgentVersion              types.String                   `tfsdk:"pinned_agent_version"`
	AppsetScmConfig                 *AppsetScmConfig               `tfsdk:"appset_scm_config"`
	AppsetInAnyNamespaceEnabled     types.Bool                     `tfsdk:"appset_in_any_namespace_enabled"`
	LogExport                       *LogExportConfig               `tfsdk:"log_export"`
}

type AppsetScmConfig struct {
	ScmProvidersDisabled       types.Bool     `tfsdk:"scm_providers_disabled"`
	AllowedScmProviders        []types.String `tfsdk:"allowed_scm_providers"`
	TokenRefStrictModeDisabled types.Bool     `tfsdk:"token_ref_strict_mode_disabled"`
}

type AppsetPlugins struct {
	Name           types.String `tfsdk:"name"`
	Token          types.String `tfsdk:"token"`
	BaseUrl        types.String `tfsdk:"base_url"`
	RequestTimeout types.Int64  `tfsdk:"request_timeout"`
}

type ManagedCluster struct {
	ClusterName types.String `tfsdk:"cluster_name"`
}

type RepoServerDelegate struct {
	ControlPlane   types.Bool      `tfsdk:"control_plane"`
	ManagedCluster *ManagedCluster `tfsdk:"managed_cluster"`
}

type ImageUpdaterDelegate struct {
	ControlPlane   types.Bool      `tfsdk:"control_plane"`
	ManagedCluster *ManagedCluster `tfsdk:"managed_cluster"`
}

type AppSetDelegate struct {
	ManagedCluster *ManagedCluster `tfsdk:"managed_cluster"`
}

type IPAllowListEntry struct {
	Ip          types.String `tfsdk:"ip"`
	Description types.String `tfsdk:"description"`
}

type HostAliases struct {
	Ip        types.String   `tfsdk:"ip"`
	Hostnames []types.String `tfsdk:"hostnames"`
}
