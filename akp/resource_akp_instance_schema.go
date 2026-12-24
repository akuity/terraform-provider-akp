package akp

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	boolplanmodifier2 "github.com/akuity/terraform-provider-akp/akp/modifiers/bool"
	listplanmodifier2 "github.com/akuity/terraform-provider-akp/akp/modifiers/list"
	mapplanmodifier2 "github.com/akuity/terraform-provider-akp/akp/modifiers/map"
	objectplanmodifier2 "github.com/akuity/terraform-provider-akp/akp/modifiers/object"
	stringplanmodifier2 "github.com/akuity/terraform-provider-akp/akp/modifiers/string"
)

func instanceSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages an Argo CD instance",
		Attributes:          getAKPInstanceAttributes(),
	}
}

func getAKPInstanceAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Instance ID",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"name": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Instance name",
			Validators: []validator.String{
				stringvalidator.LengthBetween(minInstanceNameLength, maxInstanceNameLength),
				stringvalidator.RegexMatches(resourceNameRegex, resourceNameRegexDescription),
			},
		},
		"workspace": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Workspace name for the ArgoCD instance. Defaults to the organization's default workspace.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"argocd": schema.SingleNestedAttribute{
			MarkdownDescription: "Argo CD instance configuration",
			Required:            true,
			Attributes:          getArgoCDAttributes(),
		},
		"argocd_cm": schema.MapAttribute{
			MarkdownDescription: "is aligned with the options in `argocd-cm` ConfigMap as described in the [ArgoCD Atomic Configuration](https://argo-cd.readthedocs.io/en/stable/operator-manual/declarative-setup/#atomic-configuration). For a concrete example, refer to [this documentation](https://argo-cd.readthedocs.io/en/stable/operator-manual/argocd-cm-yaml/).",
			ElementType:         types.StringType,
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Map{
				mapplanmodifier2.SuppressNonConfigKeys(),
			},
		},
		"argocd_rbac_cm": schema.MapAttribute{
			MarkdownDescription: "is aligned with the options in `argocd-rbac-cm` ConfigMap as described in the [ArgoCD Atomic Configuration](https://argo-cd.readthedocs.io/en/stable/operator-manual/declarative-setup/#atomic-configuration). For a concrete example, refer to [this documentation](https://argo-cd.readthedocs.io/en/stable/operator-manual/argocd-rbac-cm-yaml/).",
			ElementType:         types.StringType,
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Map{
				mapplanmodifier.UseStateForUnknown(),
			},
		},
		"argocd_secret": schema.MapAttribute{
			MarkdownDescription: "is aligned with the options in `argocd-secret` Secret as described in the [ArgoCD Atomic Configuration](https://argo-cd.readthedocs.io/en/stable/operator-manual/declarative-setup/#atomic-configuration). For a concrete example, refer to [this documentation](https://argo-cd.readthedocs.io/en/stable/operator-manual/argocd-secret-yaml/).",
			Optional:            true,
			Sensitive:           true,
			ElementType:         types.StringType,
		},
		"application_set_secret": schema.MapAttribute{
			MarkdownDescription: "stores secret key-value that will be used by `ApplicationSet`. For an example of how to use this in your ApplicationSet's pull request generator, see [here](https://github.com/argoproj/argo-cd/blob/master/docs/operator-manual/applicationset/Generators-Pull-Request.md#github). In this example, `tokenRef.secretName` would be application-set-secret.",
			Optional:            true,
			Sensitive:           true,
			ElementType:         types.StringType,
		},
		"argocd_notifications_cm": schema.MapAttribute{
			MarkdownDescription: "configures Argo CD notifications, and it is aligned with `argocd-notifications-cm` ConfigMap of Argo CD, for more details and examples, refer to [this documentation](https://argo-cd.readthedocs.io/en/latest/operator-manual/notifications/).",
			ElementType:         types.StringType,
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Map{
				mapplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"argocd_notifications_secret": schema.MapAttribute{
			MarkdownDescription: "contains sensitive data of Argo CD notifications, and it is aligned with `argocd-notifications-secret` Secret of Argo CD, for more details and examples, refer to [this documentation](https://argo-cd.readthedocs.io/en/stable/operator-manual/notifications/templates/#defining-and-using-secrets-within-notification-templates).",
			Optional:            true,
			Sensitive:           true,
			ElementType:         types.StringType,
		},
		"argocd_image_updater_config": schema.MapAttribute{
			MarkdownDescription: "configures Argo CD image updater, and it is aligned with `argocd-image-updater-config` ConfigMap of Argo CD, for available options and examples, refer to [this documentation](https://argocd-image-updater.readthedocs.io/en/stable/).",
			ElementType:         types.StringType,
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Map{
				mapplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"argocd_image_updater_ssh_config": schema.MapAttribute{
			MarkdownDescription: "contains the ssh configuration for Argo CD image updater, and it is aligned with `argocd-image-updater-ssh-config` ConfigMap of Argo CD, for available options and examples, refer to [this documentation](https://argocd-image-updater.readthedocs.io/en/stable/).",
			ElementType:         types.StringType,
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Map{
				mapplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"argocd_image_updater_secret": schema.MapAttribute{
			MarkdownDescription: "contains sensitive data (e.g., credentials for image updater to access registries) of Argo CD image updater, for available options and examples, refer to [this documentation](https://argocd-image-updater.readthedocs.io/en/stable/).",
			Optional:            true,
			Sensitive:           true,
			ElementType:         types.StringType,
		},
		"argocd_ssh_known_hosts_cm": schema.MapAttribute{
			MarkdownDescription: "is aligned with the options in `argocd-ssh-known-hosts-cm` ConfigMap as described in the [ArgoCD Atomic Configuration](https://argo-cd.readthedocs.io/en/stable/operator-manual/declarative-setup/#atomic-configuration). For a concrete example, refer to [this documentation](https://argo-cd.readthedocs.io/en/stable/operator-manual/argocd-ssh-known-hosts-cm-yaml/).",
			ElementType:         types.StringType,
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Map{
				mapplanmodifier.UseStateForUnknown(),
			},
		},
		"argocd_tls_certs_cm": schema.MapAttribute{
			MarkdownDescription: "is aligned with the options in `argocd-tls-certs-cm` ConfigMap as described in the [ArgoCD Atomic Configuration](https://argo-cd.readthedocs.io/en/stable/operator-manual/declarative-setup/#atomic-configuration). For a concrete example, refer to [this documentation](https://argo-cd.readthedocs.io/en/stable/operator-manual/argocd-tls-certs-cm-yaml/).",
			ElementType:         types.StringType,
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Map{
				mapplanmodifier.UseStateForUnknown(),
			},
		},
		"repo_credential_secrets": schema.MapAttribute{
			MarkdownDescription: "is a map of repo credential secrets, the key of map entry is the `name` of the secret, and the value is the aligned with options in `argocd-repositories.yaml.data` as described in the [ArgoCD Atomic Configuration](https://argo-cd.readthedocs.io/en/stable/operator-manual/declarative-setup/#atomic-configuration). For a concrete example, refer to [this documentation](https://argo-cd.readthedocs.io/en/stable/operator-manual/argocd-repositories-yaml/). Each secret's data is replaced with the values in its entry, so a removed key is removed from the secret. Removing an entry deletes that secret; secrets that this resource never managed are not deleted.",
			Optional:            true,
			Sensitive:           true,
			ElementType:         types.MapType{ElemType: types.StringType},
			Validators: []validator.Map{
				mapvalidator.KeysAre(stringvalidator.RegexMatches(regexp.MustCompile("repo-.+"), "invalid secret name, repo credential secret name should start with 'repo-'")),
			},
		},
		"repo_template_credential_secrets": schema.MapAttribute{
			MarkdownDescription: "is a map of repository credential templates secrets, the key of map entry is the `name` of the secret, and the value is the aligned with options in `argocd-repo-creds.yaml.data` as described in the [ArgoCD Atomic Configuration](https://argo-cd.readthedocs.io/en/stable/operator-manual/declarative-setup/#atomic-configuration). For a concrete example, refer to [this documentation](https://argo-cd.readthedocs.io/en/stable/operator-manual/argocd-repo-creds.yaml/). Each secret's data is replaced with the values in its entry, so a removed key is removed from the secret. Removing an entry deletes that secret; secrets that this resource never managed are not deleted.",
			Optional:            true,
			Sensitive:           true,
			ElementType:         types.MapType{ElemType: types.StringType},
			Validators: []validator.Map{
				mapvalidator.KeysAre(stringvalidator.RegexMatches(regexp.MustCompile("repo-.+"), "invalid secret name, repo template credential secret name should start with 'repo-'")),
			},
		},
		"config_management_plugins": schema.MapNestedAttribute{
			MarkdownDescription: "is a map of [Config Management Plugins](https://argo-cd.readthedocs.io/en/stable/operator-manual/config-management-plugins/#config-management-plugins), the key of map entry is the `name` of the plugin, and the value is the definition of the Config Management Plugin(v2).",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getAKPConfigManagementPluginAttributes(),
			},
		},
		"argocd_resources": schema.MapAttribute{
			MarkdownDescription: "Map of ArgoCD custom resources to be managed alongside the ArgoCD instance. Currently supported resources are: `ApplicationSet`, `Application`, `AppProject` (apiVersion `argoproj.io/v1alpha1`); `ValidatingAdmissionPolicy`, `ValidatingAdmissionPolicyBinding` (apiVersion `admissionregistration.k8s.io/v1`, policies may only match `applications` and `applicationsets` in group `argoproj.io`). Once any admission policy or binding is declared here, Terraform owns the instance's whole set of admission policies: policies not declared, including ones added in the portal, are removed.",
			Optional:            true,
			ElementType:         types.StringType,
			PlanModifiers: []planmodifier.Map{
				mapplanmodifier.UseStateForUnknown(),
			},
		},
		"managed_secrets": schema.MapNestedAttribute{
			MarkdownDescription: "is a map of [managed secrets](https://docs.akuity.io/argo-cd/settings/features/secrets), where each map key is the secret name. Managed secrets are created in the Akuity control plane and can be synced to managed clusters via `allowed_clusters` or `cluster_selector`. Terraform creates, updates, and deletes exactly the secrets in this map. Creating an entry whose name matches a secret that already exists (for example one created through the UI, API, or declarative CLI) fails with an \"already exists\" error: existing secrets are not adopted — delete the existing secret or use a different name. Removing an entry, including removing the whole attribute, deletes only secrets tracked in this resource's state. Secrets that are not listed in this map are never modified or deleted. Requires Terraform 1.11+ when `data` is set.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getManagedSecretAttributes(),
			},
		},
	}
}

func getManagedSecretAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"labels": schema.MapAttribute{
			MarkdownDescription: "Additional labels to set on the secret.",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"allowed_clusters": schema.ListAttribute{
			MarkdownDescription: "Names of managed clusters the secret is synced to. Use `ALL` to sync the secret to all clusters. Takes precedence over `cluster_selector`.",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"cluster_selector": schema.StringAttribute{
			MarkdownDescription: "Kubernetes label selector (e.g. `env=prod`) that selects the managed clusters the secret is synced to.",
			Optional:            true,
			Validators: []validator.String{
				labelSelectorValidator{},
			},
		},
		"data": schema.MapAttribute{
			MarkdownDescription: "Secret data. This attribute is write-only: values are sent to Akuity on apply but never stored in Terraform state or plan (requires Terraform 1.11+). Because previous values are not stored, changing only `data` does not produce a diff; change `data_version` to push new values. Omitting `data` keeps the existing secret data unchanged. Setting `data` to an empty map (together with a new `data_version`) removes every key from the secret.",
			Optional:            true,
			Sensitive:           true,
			WriteOnly:           true,
			ElementType:         types.StringType,
		},
		"data_version": schema.StringAttribute{
			MarkdownDescription: "Version marker for `data`. Change this value (e.g. a counter, timestamp, or hash) whenever `data` changes so Terraform detects an update and re-sends the secret data.",
			Optional:            true,
		},
	}
}

type labelSelectorValidator struct{}

func (v labelSelectorValidator) Description(_ context.Context) string {
	return "value must be a valid Kubernetes label selector"
}

func (v labelSelectorValidator) MarkdownDescription(_ context.Context) string {
	return "value must be a valid Kubernetes label selector"
}

func (v labelSelectorValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := metav1.ParseToLabelSelector(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Label Selector",
			fmt.Sprintf("Unable to parse %q as a Kubernetes label selector: %s", req.ConfigValue.ValueString(), err))
	}
}

func getArgoCDAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"spec": schema.SingleNestedAttribute{
			MarkdownDescription: "Argo CD instance spec",
			Required:            true,
			Attributes:          getArgoCDSpecAttributes(),
		},
	}
}

func getArgoCDSpecAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"description": schema.StringAttribute{
			MarkdownDescription: "Instance description",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"version": schema.StringAttribute{
			MarkdownDescription: "Argo CD version. Should be equal to any Akuity [`argocd` image tag](https://quay.io/repository/akuity/argocd?tab=tags).",
			Required:            true,
		},
		"shard": schema.StringAttribute{
			MarkdownDescription: "Workload-cluster shard (region) the instance is pinned to, by its display name (e.g. `us0`). Must be one of the shards available to the organization. Immutable: changing it forces recreation of the instance. When omitted the server places the instance on the organization's default shard.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
				// Replacement can only be triggered by a practitioner editing an explicit
				// `shard` in config, never by server-reported values ("unconfigured drift"
				// in framework terms — the documented pairing for Optional+Computed).
				// With UseStateForUnknown above, an unconfigured shard always plans equal
				// to state, so plain RequiresReplace would behave the same today; the
				// IfConfigured variant keeps that guarantee structural rather than
				// dependent on the modifier ordering.
				stringplanmodifier.RequiresReplaceIfConfigured(),
			},
		},
		"instance_spec": schema.SingleNestedAttribute{
			MarkdownDescription: "Argo CD instance spec",
			Required:            true,
			Attributes:          getInstanceSpecAttributes(),
		},
	}
}

func getInstanceSpecAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"subdomain": schema.StringAttribute{
			MarkdownDescription: "Instance subdomain. By default equals to instance id",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"declarative_management_enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable Declarative Management",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"extensions": schema.ListNestedAttribute{
			MarkdownDescription: "Extensions",
			Optional:            true,
			Computed:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getArgoCDExtensionInstallEntryAttributes(),
			},
			PlanModifiers: []planmodifier.List{
				listplanmodifier2.IgnoreWhenNotConfigured(),
			},
		},
		"cluster_customization_defaults": schema.SingleNestedAttribute{
			MarkdownDescription: "Default values for cluster agents",
			Optional:            true,
			Computed:            true,
			Attributes:          getClusterCustomizationAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"image_updater_enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable Image Updater",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
				boolplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"backend_ip_allow_list_enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable ip allow list for cluster agents",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
				boolplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"repo_server_delegate": schema.SingleNestedAttribute{
			MarkdownDescription: "In case some clusters don't have network access to your private Git provider you can delegate these operations to one specific cluster.",
			Optional:            true,
			Attributes:          getRepoServerDelegateAttributes(),
		},
		"prefer_control_plane_repo_server": schema.BoolAttribute{
			MarkdownDescription: "When enabled, manifests for any repository used by an in-cluster application are generated by the control plane Repo Server instead of a managed cluster Repo Server, even when the request is for a non in-cluster application that shares the repository. Mutually exclusive with `repo_server_delegate`.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
				boolplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"audit_extension_enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable Audit Extension. Set this to `true` to install Audit Extension to Argo CD instance.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
				boolplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"sync_history_extension_enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable Sync History Extension. Sync count and duration graphs as well as event details table on Argo CD application details page.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
				boolplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"image_updater_delegate": schema.SingleNestedAttribute{
			MarkdownDescription: "Select cluster in which you want to Install Image Updater",
			Optional:            true,
			Attributes:          getImageUpdaterDelegateAttributes(),
		},
		"app_set_delegate": schema.SingleNestedAttribute{
			MarkdownDescription: "Select cluster in which you want to Install Application Set controller",
			Optional:            true,
			Attributes:          getAppSetDelegateAttributes(),
		},
		"application_set_extension": schema.SingleNestedAttribute{
			MarkdownDescription: "Configuration for the ApplicationSet extension, enabling the controller and UI integration within Argo CD.",
			Optional:            true,
			Computed:            true,
			Attributes:          getApplicationSetExtensionAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"appset_policy": schema.SingleNestedAttribute{
			MarkdownDescription: "Configures Application Set policy settings.",
			Optional:            true,
			Computed:            true,
			Attributes:          getAppsetPolicyAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"appset_new_git_file_globbing_enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable doublestar globbing for the Application Set git file generator. By default `*` matches across directories (like `**`); the new globbing treats `*` as a single path segment. Existing generators written for the old behavior may stop matching.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
				boolplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"appset_scm_config": schema.SingleNestedAttribute{
			MarkdownDescription: "SCM Provider and Pull Request generator settings of the Application Set controller. Omit it to keep the current settings; set the fields explicitly to reset them. Defaults: generators on, no URL allow list, tokenRef strict mode on.",
			Optional:            true,
			Computed:            true,
			Attributes:          getAppsetScmConfigAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"appset_in_any_namespace_enabled": schema.BoolAttribute{
			MarkdownDescription: "Let the Application Set controller reconcile ApplicationSets in any namespace (all but kube-system). Requires `app_in_any_namespace_config.enabled`, and `appset_scm_config` with the generators disabled or an allow list set.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
				boolplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"pinned_agent_version": schema.StringAttribute{
			MarkdownDescription: "Agent version every cluster of the instance is pinned to. Setting it moves all clusters to that version and rejects per-cluster version changes until unpinned. Empty means unpinned: each cluster follows its own target version." + pinnedAgentVersionRemovalNote,
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
				stringplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"host_aliases": schema.ListNestedAttribute{
			MarkdownDescription: "Host Aliases that override the DNS entries for control plane Argo CD components such as API Server and Dex.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getHostAliasAttributes(),
			},
		},
		"mcp_server": schema.SingleNestedAttribute{
			MarkdownDescription: "MCP server configuration for the instance. Turns MCP agent access on or off: the instance's own `/mcp` endpoint and instance actions performed through the organization's platform MCP endpoint. Enabling it requires the organization's MCP server feature.",
			Optional:            true,
			Computed:            true,
			Attributes:          getMCPServerConfigAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"log_export": schema.SingleNestedAttribute{
			MarkdownDescription: "Exports the instance's control plane component logs to a destination you own, such as a log store or SIEM. Only lines written after export is turned on are sent. Enabling it requires the organization's log export feature.",
			Optional:            true,
			Computed:            true,
			Attributes:          getLogExportAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"crossplane_extension": schema.SingleNestedAttribute{
			MarkdownDescription: "Custom Resource Definition group name that identifies the Crossplane resource in kubernetes. We will include built-in crossplane resources. Note that you can use glob pattern to match the group. ie. *.crossplane.io",
			Optional:            true,
			Computed:            true,
			Attributes:          getCrossplaneExtensionAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"agent_permissions_rules": schema.ListNestedAttribute{
			MarkdownDescription: "The ability to configure agent permissions rules.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getAgentPermissionsRuleAttributes(),
			},
		},
		"fqdn": schema.StringAttribute{
			MarkdownDescription: "Configures the FQDN for the argocd instance, for ingress URL, domain suffix, etc.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
				stringplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"multi_cluster_k8s_dashboard_enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable the KubeVision feature",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
				boolplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"app_in_any_namespace_config": schema.SingleNestedAttribute{
			MarkdownDescription: "App in any namespace config",
			Optional:            true,
			Computed:            true,
			Attributes:          getAppInAnyNamespaceConfigAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"secrets": schema.SingleNestedAttribute{
			MarkdownDescription: "Cross-cluster secret synchronization configuration. Selects which Kubernetes Secrets are synchronized from source clusters to destination clusters. Secrets opt in by carrying the `akuity.io/secret-sync: \"true\"` label (sensitive control-plane Secrets like `argocd-secret` are protected and cannot be synced).",
			Optional:            true,
			Attributes:          getSecretsManagementConfigAttributes(),
		},
		"appset_plugins": schema.ListNestedAttribute{
			MarkdownDescription: "Application Set plugins",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getAppsetPluginsAttributes(),
			},
		},
		"akuity_intelligence_extension": schema.SingleNestedAttribute{
			MarkdownDescription: "Akuity Intelligence Extension configuration for enhanced AI-powered features",
			Optional:            true,
			Computed:            true,
			Attributes:          getAkuityIntelligenceExtensionAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"cluster_addons_extension": schema.SingleNestedAttribute{
			MarkdownDescription: "Cluster Addons Extension configuration for managing cluster addons. Enabling it requires the fleet management feature on the organization; an instance that already has it enabled keeps it, but once disabled it cannot be re-enabled without that feature.",
			Optional:            true,
			Computed:            true,
			Attributes:          getClusterAddonsExtensionAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"kube_vision_config": schema.SingleNestedAttribute{
			MarkdownDescription: "Advanced Akuity Intelligence configuration like CVE scanning and AI runbooks",
			Optional:            true,
			Computed:            true,
			Attributes:          getKubeVisionConfigAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"metrics_ingress_username": schema.StringAttribute{
			MarkdownDescription: "Username for metrics ingress authentication",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
				stringplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"metrics_ingress_password_hash": schema.StringAttribute{
			MarkdownDescription: "Password hash for metrics ingress authentication",
			Optional:            true,
			Sensitive:           true,
		},
		"privileged_notification_cluster": schema.StringAttribute{
			MarkdownDescription: "Cluster name where notifications controller will be installed with elevated privileges to see controlplane and intg. cluster apps",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
				stringplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"manifest_generation": schema.SingleNestedAttribute{
			MarkdownDescription: "Manifest generation configuration for config management tool versions",
			Optional:            true,
			Computed:            true,
			Attributes:          getManifestGenerationAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"termination_protection_enabled": schema.BoolAttribute{
			MarkdownDescription: "When enabled, prevents accidental deletion of this Argo CD instance.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
				boolplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"termination_protection_notes": schema.StringAttribute{
			MarkdownDescription: "Notes describing why termination protection is enabled for this Argo CD instance.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
				stringplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"connectivity": schema.StringAttribute{
			MarkdownDescription: "How the Argo CD instance is reached. One of `public` (internet) or `private` (AWS PrivateLink). Defaults to `public`.",
			Optional:            true,
			Computed:            true,
			Validators: []validator.String{
				stringvalidator.OneOf("public", "private"),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
	}
}

func getManifestGenerationAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"kustomize": schema.SingleNestedAttribute{
			MarkdownDescription: "Kustomize version configuration",
			Optional:            true,
			Computed:            true,
			Attributes:          getConfigManagementToolVersionsAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
	}
}

func getConfigManagementToolVersionsAttributes() map[string]schema.Attribute {
	semverValidator := stringvalidator.RegexMatches(
		regexp.MustCompile(`^v\d+\.\d+\.\d+$`),
		"must be a semantic version with 'v' prefix (e.g. \"v5.8.1\")",
	)
	return map[string]schema.Attribute{
		"default_version": schema.StringAttribute{
			MarkdownDescription: "Default version of the config management tool (e.g. \"v5.8.1\")",
			Optional:            true,
			Validators:          []validator.String{semverValidator},
		},
		"additional_versions": schema.ListAttribute{
			MarkdownDescription: "Additional versions of the config management tool (e.g. [\"v5.7.0\", \"v5.8.0\"])",
			Optional:            true,
			ElementType:         types.StringType,
			Validators:          []validator.List{listvalidator.ValueStringsAre(semverValidator)},
		},
	}
}

func getAppsetPluginsAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"name": schema.StringAttribute{
			MarkdownDescription: "Plugin name",
			Required:            true,
		},
		"token": schema.StringAttribute{
			MarkdownDescription: "Secret key reference for the plugin token: `$<secret>:<key>`, such as `$application-set-secret:<key>`, or `$<key>` for a key in `argocd-secret`",
			Required:            true,
		},
		"base_url": schema.StringAttribute{
			MarkdownDescription: "Plugin base URL",
			Required:            true,
		},
		"request_timeout": schema.Int64Attribute{
			MarkdownDescription: "Plugin request timeout",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
			},
		},
	}
}

func getHostAliasAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"hostnames": schema.ListAttribute{
			MarkdownDescription: "List of hostnames",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"ip": schema.StringAttribute{
			MarkdownDescription: "IP address",
			Required:            true,
		},
	}
}

func getAppsetPolicyAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"policy": schema.StringAttribute{
			MarkdownDescription: "Policy restricts what types of modifications will be made to managed Argo CD `Application` resources.\nAvailable options: `sync`, `create-only`, `create-delete`, and `create-update`.\n  - Policy `sync`(default): Update and delete are allowed.\n  - Policy `create-only`: Prevents ApplicationSet controller from modifying or deleting Applications.\n  - Policy `create-update`: Prevents ApplicationSet controller from deleting Applications. Update is allowed.\n  - Policy `create-delete`: Prevents ApplicationSet controller from modifying Applications, Delete is allowed.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
			Validators: []validator.String{
				stringvalidator.OneOf("sync", "create-only", "create-update", "create-delete"),
			},
		},
		"override_policy": schema.BoolAttribute{
			MarkdownDescription: "Allows per `ApplicationSet` sync policy.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
	}
}

func getArgoCDExtensionInstallEntryAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			MarkdownDescription: "Extension ID",
			Required:            true,
		},
		"version": schema.StringAttribute{
			MarkdownDescription: "Extension version",
			Required:            true,
		},
	}
}

func getClusterCustomizationAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"auto_upgrade_disabled": schema.BoolAttribute{
			MarkdownDescription: "Disable Agents Auto Upgrade. On resource update terraform will try to update the agent if this is set to `true`. Otherwise agent will update itself automatically",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"kustomization": schema.StringAttribute{
			MarkdownDescription: "Kustomize configuration that will be applied to generated agent installation manifests",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"app_replication": schema.BoolAttribute{
			MarkdownDescription: "Enables Argo CD state replication to the managed cluster that allows disconnecting the cluster from Akuity Platform without losing core Argocd features",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"redis_tunneling": schema.BoolAttribute{
			MarkdownDescription: "Enables the ability to connect to Redis over a web-socket tunnel that allows using Akuity agent behind HTTPS proxy",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"server_side_diff_enabled": schema.BoolAttribute{
			MarkdownDescription: "Enables the ability to set server-side diff on the application-controller.",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"connectivity": schema.StringAttribute{
			MarkdownDescription: "Default agent connectivity applied to new agents. One of `public` (internet) or `private` (AWS PrivateLink).",
			Optional:            true,
			Computed:            true,
			Validators: []validator.String{
				stringvalidator.OneOf("public", "private"),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"custom_ca_bundle": schema.StringAttribute{
			MarkdownDescription: "Default PEM bundle of one or more CA certificates applied to new clusters that do not specify their own. Certificates must be unexpired." + instanceCABundleRemovalNote,
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
				stringplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"size": schema.StringAttribute{
			MarkdownDescription: "Default agent size applied to new clusters that do not specify their own. One of `small`, `medium`, `large` or `auto`. A Custom default is expressed as `large` plus resource patches in `kustomization`.",
			Optional:            true,
			Computed:            true,
			Validators: []validator.String{
				stringvalidator.OneOf("small", "medium", "large", "auto"),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
				stringplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"autoscaler_config": schema.SingleNestedAttribute{
			MarkdownDescription: "Default min/max scaling limits applied when `size` is `auto`. Required for an `auto` default, ignored for any other size.",
			Optional:            true,
			Attributes:          getAutoScalerConfigAttributes(),
		},
	}
}

func getRepoServerDelegateAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"control_plane": schema.BoolAttribute{
			MarkdownDescription: "If use control plane or not",
			Required:            true,
		},
		"managed_cluster": schema.SingleNestedAttribute{
			MarkdownDescription: "If use managed cluster or not",
			Optional:            true,
			Attributes:          getManagedClusterAttributes(),
		},
	}
}

func getImageUpdaterDelegateAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"control_plane": schema.BoolAttribute{
			MarkdownDescription: "If use control plane or not",
			Required:            true,
		},
		"managed_cluster": schema.SingleNestedAttribute{
			MarkdownDescription: "If use managed cluster or not",
			Optional:            true,
			Attributes:          getManagedClusterAttributes(),
		},
	}
}

func getAppSetDelegateAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"managed_cluster": schema.SingleNestedAttribute{
			MarkdownDescription: "Use managed cluster",
			Optional:            true,
			Attributes:          getManagedClusterAttributes(),
		},
	}
}

func getManagedClusterAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"cluster_name": schema.StringAttribute{
			MarkdownDescription: "Cluster name",
			Required:            true,
		},
	}
}

func getAKPConfigManagementPluginAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"enabled": schema.BoolAttribute{
			MarkdownDescription: "Whether this plugin is enabled or not. Default to false.",
			Computed:            true,
			Optional:            true,
			Default:             booldefault.StaticBool(false),
		},
		"image": schema.StringAttribute{
			MarkdownDescription: "Image to use for the plugin",
			Required:            true,
		},
		"spec": schema.SingleNestedAttribute{
			MarkdownDescription: "Plugin spec",
			Required:            true,
			Attributes:          getPluginSpecAttributes(),
		},
	}
}

func getPluginSpecAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"version": schema.StringAttribute{
			MarkdownDescription: "Plugin version",
			Optional:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier2.SuppressProtobufDefault(),
			},
		},
		"init": schema.SingleNestedAttribute{
			MarkdownDescription: "The init command runs in the Application source directory at the beginning of each manifest generation. The init command can output anything. A non-zero status code will fail manifest generation. Init always happens immediately before generate, but its output is not treated as manifests. This is a good place to, for example, download chart dependencies.",
			Optional:            true,
			Attributes:          getCommandAttributes(),
		},
		"generate": schema.SingleNestedAttribute{
			MarkdownDescription: "The generate command runs in the Application source directory each time manifests are generated. Standard output must be ONLY valid Kubernetes Objects in either YAML or JSON. A non-zero exit code will fail manifest generation. Error output will be sent to the UI, so avoid printing sensitive information (such as secrets).",
			Required:            true,
			Attributes:          getCommandAttributes(),
		},
		"discover": schema.SingleNestedAttribute{
			MarkdownDescription: "The discovery config is applied to a repository. If every configured discovery tool matches, then the plugin may be used to generate manifests for Applications using the repository. If the discovery config is omitted then the plugin will not match any application but can still be invoked explicitly by specifying the plugin name in the app spec. Only one of fileName, find.glob, or find.command should be specified. If multiple are specified then only the first (in that order) is evaluated.",
			Optional:            true,
			Attributes:          getDiscoverAttributes(),
		},
		"parameters": schema.SingleNestedAttribute{
			MarkdownDescription: "The parameters config describes what parameters the UI should display for an Application. It is up to the user to actually set parameters in the Application manifest (in spec.source.plugin.parameters). The announcements only inform the \"Parameters\" tab in the App Details page of the UI.",
			Optional:            true,
			Attributes:          getParametersAttributes(),
		},
		"preserve_file_mode": schema.BoolAttribute{
			MarkdownDescription: "Passes repository files to the plugin with their original file mode instead of resetting it. Dangerous since the repository might contain executable files. Set to true only if you trust the CMP plugin authors. Set to false by default.",
			Computed:            true,
			Optional:            true,
			Default:             booldefault.StaticBool(false),
		},
		"provide_git_creds": schema.BoolAttribute{
			MarkdownDescription: "Lets the plugin obtain the git credentials for the Application's source repository from the repo-server during manifest generation. Dangerous since the plugin can then authenticate as Argo CD against that repository. Set to true only if you trust the CMP plugin authors. Set to false by default.",
			Computed:            true,
			Optional:            true,
			Default:             booldefault.StaticBool(false),
		},
	}
}

func getCommandAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"command": schema.ListAttribute{
			MarkdownDescription: "Command",
			Required:            true,
			ElementType:         types.StringType,
		},
		"args": schema.ListAttribute{
			MarkdownDescription: "Arguments of the command",
			Optional:            true,
			ElementType:         types.StringType,
		},
	}
}

func getDiscoverAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"find": schema.SingleNestedAttribute{
			MarkdownDescription: "Find config",
			Optional:            true,
			Attributes:          getFindAttributes(),
		},
		"file_name": schema.StringAttribute{
			MarkdownDescription: "A glob pattern (https://pkg.go.dev/path/filepath#Glob) that is applied to the Application's source directory. If there is a match, this plugin may be used for the Application.",
			Optional:            true,
		},
	}
}

func getFindAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"command": schema.ListAttribute{
			MarkdownDescription: "The find command runs in the repository's root directory. To match, it must exit with status code 0 and produce non-empty output to standard out.",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"args": schema.ListAttribute{
			MarkdownDescription: "Arguments for the find command",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"glob": schema.StringAttribute{
			MarkdownDescription: "This does the same thing as `file_name`, but it supports double-start (nested directory) glob patterns.",
			Optional:            true,
		},
	}
}

func getParametersAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"static": schema.ListNestedAttribute{
			MarkdownDescription: "Static parameter announcements are sent to the UI for all Applications handled by this plugin. Think of the `string`, `array`, and `map` values set here as defaults. It is up to the plugin author to make sure that these default values actually reflect the plugin's behavior if the user doesn't explicitly set different values for those parameters.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getParameterAnnouncementAttributes(),
			},
		},
		"dynamic": schema.SingleNestedAttribute{
			MarkdownDescription: "Dynamic parameter announcements are announcements specific to an Application handled by this plugin. For example, the values for a Helm chart's values.yaml file could be sent as parameter announcements.",
			Optional:            true,
			Attributes:          getDynamicAttributes(),
		},
	}
}

func getParameterAnnouncementAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"name": schema.StringAttribute{
			MarkdownDescription: "Parameter name",
			Optional:            true,
		},
		"title": schema.StringAttribute{
			MarkdownDescription: "Title and description of the parameter",
			Optional:            true,
		},
		"tooltip": schema.StringAttribute{
			MarkdownDescription: "Tooltip of the Parameter, will be shown when hovering over the title",
			Optional:            true,
		},
		"required": schema.BoolAttribute{
			MarkdownDescription: "Whether the Parameter is required or not. If this field is set to true, the UI will indicate to the user that they must set the value. Default to false.",
			Optional:            true,
			Computed:            true,
			Default:             booldefault.StaticBool(false),
		},
		"item_type": schema.StringAttribute{
			MarkdownDescription: "Item type tells the UI how to present the parameter's value (or, for arrays and maps, values). Default is `string`. Examples of other types which may be supported in the future are `boolean` or `number`. Even if the itemType is not `string`, the parameter value from the Application spec will be sent to the plugin as a string. It's up to the plugin to do the appropriate conversion.",
			Optional:            true,
		},
		"collection_type": schema.StringAttribute{
			MarkdownDescription: "Collection Type describes what type of value this parameter accepts (string, array, or map) and allows the UI to present a form to match that type. Default is `string`. This field must be present for non-string types. It will not be inferred from the presence of an `array` or `map` field.",
			Optional:            true,
		},
		"string": schema.StringAttribute{
			MarkdownDescription: "This field communicates the parameter's default value to the UI if the parameter is a `string`.",
			Optional:            true,
		},
		"array": schema.ListAttribute{
			MarkdownDescription: "This field communicates the parameter's default value to the UI if the parameter is an `array`.",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"map": schema.MapAttribute{
			MarkdownDescription: "This field communicates the parameter's default value to the UI if the parameter is a `map`.",
			Optional:            true,
			ElementType:         types.StringType,
		},
	}
}

func getDynamicAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"command": schema.ListAttribute{
			MarkdownDescription: "The command will run in an Application's source directory. Standard output must be JSON matching the schema of the static parameter announcements list.",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"args": schema.ListAttribute{
			MarkdownDescription: "Arguments of the command",
			Optional:            true,
			ElementType:         types.StringType,
		},
	}
}

func getAgentPermissionsRuleAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"api_groups": schema.ListAttribute{
			MarkdownDescription: "API groups of the rule.",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"resources": schema.ListAttribute{
			MarkdownDescription: "Resources of the rule.",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"verbs": schema.ListAttribute{
			MarkdownDescription: "Verbs of the rule.",
			Optional:            true,
			ElementType:         types.StringType,
		},
	}
}

func getCrossplaneExtensionAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"resources": schema.ListNestedAttribute{
			MarkdownDescription: "Glob patterns of the resources to match.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getCrossplaneExtensionResourceAttributes(),
			},
		},
	}
}

func getCrossplaneExtensionResourceAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"group": schema.StringAttribute{
			MarkdownDescription: "Glob pattern of the group to match.",
			Optional:            true,
		},
	}
}

func getAppsetScmConfigAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"scm_providers_disabled": schema.BoolAttribute{
			MarkdownDescription: "Turns the SCM Provider and Pull Request generators off. Defaults to `false` (generators run).",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"allowed_scm_providers": schema.ListAttribute{
			MarkdownDescription: "Custom SCM provider API URLs (protocol included, exact match) the generators may call. Empty allows any URL. Providers without a custom API URL are always allowed.",
			Optional:            true,
			Computed:            true,
			ElementType:         types.StringType,
			PlanModifiers: []planmodifier.List{
				listplanmodifier.UseStateForUnknown(),
			},
		},
		"token_ref_strict_mode_disabled": schema.BoolAttribute{
			MarkdownDescription: "Lets `tokenRef` read secrets without the `argocd.argoproj.io/secret-type=scm-creds` label. Defaults to `false` (strict mode on).",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
	}
}

func getAppInAnyNamespaceConfigAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"enabled": schema.BoolAttribute{
			MarkdownDescription: "Whether the app in any namespace config is enabled or not.",
			Optional:            true,
		},
	}
}

func getApplicationSetExtensionAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable ApplicationSet Extension support.",
			Optional:            true,
		},
	}
}

func getAkuityIntelligenceExtensionAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable Akuity Intelligence Extension for AI-powered features",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"allowed_usernames": schema.ListAttribute{
			MarkdownDescription: "List of usernames allowed to use AI features",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"allowed_groups": schema.ListAttribute{
			MarkdownDescription: "List of groups allowed to use AI features",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"ai_support_engineer_enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable AI support engineer functionality",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
	}
}

func getClusterAddonsExtensionAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable Cluster Addons Extension for managing cluster addons",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"allowed_usernames": schema.ListAttribute{
			MarkdownDescription: "List of usernames allowed to manage cluster addons",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"allowed_groups": schema.ListAttribute{
			MarkdownDescription: "List of groups allowed to manage cluster addons",
			Optional:            true,
			ElementType:         types.StringType,
		},
	}
}

func getKubeVisionConfigAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"cve_scan_config": schema.SingleNestedAttribute{
			MarkdownDescription: "CVE scanning configuration",
			Optional:            true,
			Computed:            true,
			Attributes:          getCveScanConfigAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"ai_config": schema.SingleNestedAttribute{
			MarkdownDescription: "AI advanced configuration like runbooks and incidents",
			Optional:            true,
			Attributes:          getAIConfigAttributes(),
		},
		"additional_attributes": schema.ListNestedAttribute{
			MarkdownDescription: "Additional attributes to include when syncing resources to KubeVision",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getAdditionalAttributeRuleAttributes(),
			},
		},
	}
}

func getAdditionalAttributeRuleAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"group": schema.StringAttribute{
			MarkdownDescription: "Kubernetes resource group",
			Optional:            true,
		},
		"kind": schema.StringAttribute{
			MarkdownDescription: "Kubernetes resource kind",
			Optional:            true,
		},
		"annotations": schema.ListAttribute{
			MarkdownDescription: "List of annotations to include",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"labels": schema.ListAttribute{
			MarkdownDescription: "List of labels to include",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"namespace": schema.StringAttribute{
			MarkdownDescription: "Kubernetes namespace",
			Optional:            true,
		},
	}
}

func getCveScanConfigAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"scan_enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable CVE scanning",
			Optional:            true,
		},
		"rescan_interval": schema.StringAttribute{
			MarkdownDescription: "CVE rescan interval",
			Optional:            true,
		},
	}
}

func getAIConfigAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"runbooks": schema.ListNestedAttribute{
			MarkdownDescription: "List of AI runbooks to use for incident resolution",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getRunbookAttributes(),
			},
		},
		"incidents": schema.SingleNestedAttribute{
			MarkdownDescription: "Incident configuration",
			Optional:            true,
			Computed:            true,
			Attributes:          getIncidentsConfigAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"argocd_slack_service": schema.StringAttribute{
			MarkdownDescription: "ArgoCD Slack service configuration",
			Optional:            true,
		},
		"argocd_slack_channels": schema.ListAttribute{
			MarkdownDescription: "List of ArgoCD Slack channels",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"runbook_repos": schema.ListNestedAttribute{
			MarkdownDescription: "Git repositories from which runbooks are periodically synced",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getRunbookRepoAttributes(),
			},
		},
		"inherit_argocd_subscription_triggers": schema.ListAttribute{
			MarkdownDescription: "Argo CD Notifications trigger names (e.g. \"on-health-degraded\"). An incident whose runbook names no Slack channel posts to the first channel its Application subscribes to for these triggers, or its AppProject's when the Application subscribes none. Names are exact, globs are rejected. Empty disables it. Set it to `[]` to turn it off: removing the attribute leaves the stored value in place.",
			Optional:            true,
			ElementType:         types.StringType,
		},
	}
}

func getRunbookRepoAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"repo_url": schema.StringAttribute{
			MarkdownDescription: "Git repository URL",
			Required:            true,
		},
		"revision": schema.StringAttribute{
			MarkdownDescription: "Git revision (branch, tag, or commit SHA)",
			Optional:            true,
		},
		"path": schema.StringAttribute{
			MarkdownDescription: "Path within the repository to scan for runbooks",
			Optional:            true,
		},
		"applied_for": schema.MapNestedAttribute{
			MarkdownDescription: "Per-runbook applied_to overrides keyed by runbook name. Overrides any applied_to set in the runbook's front matter.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getTargetSelectorAttributes(),
			},
		},
	}
}

func getRunbookAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"name": schema.StringAttribute{
			MarkdownDescription: "Runbook name",
			Required:            true,
		},
		"content": schema.StringAttribute{
			MarkdownDescription: "Runbook content",
			Required:            true,
		},
		"applied_to": schema.SingleNestedAttribute{
			MarkdownDescription: "Target selector for runbook application",
			Optional:            true,
			Computed:            true,
			Attributes:          getTargetSelectorAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"slack_channel_names": schema.ListAttribute{
			MarkdownDescription: "List of Slack channel names for runbook notifications",
			Optional:            true,
			ElementType:         types.StringType,
		},
	}
}

func getIncidentsConfigAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"triggers": schema.ListNestedAttribute{
			MarkdownDescription: "List of incident triggers",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getTargetSelectorAttributes(),
			},
		},
		"webhooks": schema.ListNestedAttribute{
			MarkdownDescription: "List of incident webhooks",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getIncidentWebhookConfigAttributes(),
			},
		},
		"grouping": schema.SingleNestedAttribute{
			MarkdownDescription: "Incident grouping configuration",
			Optional:            true,
			Computed:            true,
			Attributes:          getIncidentsGroupingConfigAttributes(),
			PlanModifiers: []planmodifier.Object{
				objectplanmodifier2.UseStateForNullUnknown(),
			},
		},
		"investigation_approval": schema.SingleNestedAttribute{
			MarkdownDescription: "Incident investigation approval configuration",
			Optional:            true,
			Attributes:          getIncidentInvestigationApprovalConfigAttributes(),
		},
	}
}

func getIncidentInvestigationApprovalConfigAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"scopes": schema.ListNestedAttribute{
			MarkdownDescription: "List of incident investigation approval scopes",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getIncidentInvestigationApprovalScopeAttributes(),
			},
		},
	}
}

func getIncidentInvestigationApprovalScopeAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"argocd_applications": schema.ListAttribute{
			MarkdownDescription: "List of ArgoCD applications in scope for investigation approval",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"k8s_namespaces": schema.ListAttribute{
			MarkdownDescription: "List of Kubernetes namespaces in scope for investigation approval",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"clusters": schema.ListAttribute{
			MarkdownDescription: "List of clusters in scope for investigation approval",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"consecutive_auto_closures": schema.Int64Attribute{
			MarkdownDescription: "Number of consecutive auto-closures before investigation approval is required",
			Optional:            true,
		},
	}
}

func getIncidentsGroupingConfigAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"k8s_namespaces": schema.ListAttribute{
			MarkdownDescription: "List of Kubernetes namespaces for incident grouping",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"argocd_application_names": schema.ListAttribute{
			MarkdownDescription: "List of ArgoCD application names for incident grouping",
			Optional:            true,
			ElementType:         types.StringType,
		},
	}
}

func getTargetSelectorAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"argocd_applications": schema.ListAttribute{
			MarkdownDescription: "List of ArgoCD applications to trigger an incident.",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"k8s_namespaces": schema.ListAttribute{
			MarkdownDescription: "List of Kubernetes namespaces to trigger an incident.",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"clusters": schema.ListAttribute{
			MarkdownDescription: "List of clusters to trigger an incident.",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"degraded_for": schema.StringAttribute{
			MarkdownDescription: "Trigger an incident after this duration of degradation. Can be a duration string like '1h' '10m' or '10s'.",
			Optional:            true,
		},
	}
}

func getIncidentWebhookConfigAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"name": schema.StringAttribute{
			MarkdownDescription: "Webhook name",
			Required:            true,
		},
		"description_path": schema.StringAttribute{
			MarkdownDescription: "JSON path for description field",
			Optional:            true,
		},
		"cluster_path": schema.StringAttribute{
			MarkdownDescription: "JSON path for cluster field",
			Optional:            true,
		},
		"k8s_namespace_path": schema.StringAttribute{
			MarkdownDescription: "JSON path for Kubernetes namespace field",
			Optional:            true,
		},
		"argocd_application_name_path": schema.StringAttribute{
			MarkdownDescription: "JSON path for ArgoCD application name field",
			Optional:            true,
		},
		"argocd_application_namespace_path": schema.StringAttribute{
			MarkdownDescription: "JSON path for ArgoCD application namespace field",
			Optional:            true,
		},
		"title_path": schema.StringAttribute{
			MarkdownDescription: "JSON path for incident title field",
			Optional:            true,
		},
	}
}

func getSecretsManagementConfigAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"sources": schema.ListNestedAttribute{
			MarkdownDescription: "Selectors picking the clusters and Secrets to use as synchronization sources. A source matches when both the cluster and secret selectors are satisfied; if a selector is omitted, all clusters or all secrets are selected.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getClusterSecretMappingAttributes(),
			},
		},
	}
}

func getClusterSecretMappingAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"clusters": schema.SingleNestedAttribute{
			MarkdownDescription: "Cluster selector. If omitted, all clusters are selected.",
			Optional:            true,
			Attributes:          getObjectSelectorAttributes(),
		},
		"secrets": schema.SingleNestedAttribute{
			MarkdownDescription: "Secret selector. If omitted, all secrets are selected.",
			Optional:            true,
			Attributes:          getObjectSelectorAttributes(),
		},
	}
}

func getObjectSelectorAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"match_labels": schema.MapAttribute{
			MarkdownDescription: "A map of {key,value} pairs. A single entry is equivalent to a `match_expressions` entry with operator `In` and a single value. Requirements are ANDed.",
			Optional:            true,
			ElementType:         types.StringType,
		},
		"match_expressions": schema.ListNestedAttribute{
			MarkdownDescription: "A list of label selector requirements. Requirements are ANDed.",
			Optional:            true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: getLabelSelectorRequirementAttributes(),
			},
		},
	}
}

func getLabelSelectorRequirementAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"key": schema.StringAttribute{
			MarkdownDescription: "The label key that the selector applies to.",
			Optional:            true,
		},
		"operator": schema.StringAttribute{
			MarkdownDescription: "Operator representing the key's relationship to the values. Valid operators are `In`, `NotIn`, `Exists`, and `DoesNotExist`.",
			Optional:            true,
			Validators: []validator.String{
				stringvalidator.OneOf("In", "NotIn", "Exists", "DoesNotExist"),
			},
		},
		"values": schema.ListAttribute{
			MarkdownDescription: "Array of string values. Must be non-empty for `In`/`NotIn` and must be empty for `Exists`/`DoesNotExist`.",
			Optional:            true,
			ElementType:         types.StringType,
		},
	}
}

func getLogExportAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"enabled": schema.BoolAttribute{
			MarkdownDescription: "Export the instance's component logs",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
		"components": schema.ListAttribute{
			MarkdownDescription: "Components to export, by the names the component logs accept. Leave unset to export every component.",
			ElementType:         types.StringType,
			Optional:            true,
		},
		"destination": schema.SingleNestedAttribute{
			MarkdownDescription: "Where the logs are sent. Exactly one destination type is set.",
			Optional:            true,
			Attributes: map[string]schema.Attribute{
				"otlp": schema.SingleNestedAttribute{
					MarkdownDescription: "An OpenTelemetry (OTLP) endpoint",
					Optional:            true,
					Attributes:          getLogExportOTLPAttributes(),
				},
			},
		},
	}
}

func getLogExportOTLPAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"endpoint": schema.StringAttribute{
			MarkdownDescription: "URL of the collector, such as `https://collector.example.com:4317`. It must use https and a public address.",
			Required:            true,
		},
		"protocol": schema.StringAttribute{
			MarkdownDescription: "OTLP transport: `grpc` or `http`",
			Required:            true,
			Validators: []validator.String{
				stringvalidator.OneOf("grpc", "http"),
			},
		},
		"headers": schema.MapAttribute{
			MarkdownDescription: "Headers sent with every export request, usually credentials. They are write-only: the platform never returns them, so a change made outside Terraform is not detected. Removing a header here does not remove it from the instance; changing `endpoint` requires every header to be set.",
			ElementType:         types.StringType,
			Optional:            true,
			Sensitive:           true,
		},
	}
}

func getMCPServerConfigAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"enabled": schema.BoolAttribute{
			MarkdownDescription: "Enable MCP agent access for the instance",
			Optional:            true,
			Computed:            true,
			PlanModifiers: []planmodifier.Bool{
				boolplanmodifier.UseStateForUnknown(),
			},
		},
	}
}
