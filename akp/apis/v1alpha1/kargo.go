// This is an auto-generated file. DO NOT EDIT
/*
Copyright 2023 Akuity, Inc.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type Kargo struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec KargoSpec `json:"spec,omitempty"`
}

type KargoSpec struct {
	Description       string            `json:"description"`
	Version           string            `json:"version"`
	Shard             string            `json:"shard,omitempty"`
	KargoInstanceSpec KargoInstanceSpec `json:"kargoInstanceSpec,omitempty"`
	Fqdn              string            `json:"fqdn,omitempty"`
	Subdomain         string            `json:"subdomain,omitempty"`
	OidcConfig        *KargoOidcConfig  `json:"oidcConfig,omitempty"`
}

type KargoPredefinedAccountClaimValue struct {
	Values []string `json:"values"`
}

type KargoPredefinedAccountData struct {
	Claims map[string]KargoPredefinedAccountClaimValue `json:"claims,omitempty"`
}

type KargoOidcConfig struct {
	Enabled               *bool                       `json:"enabled"`
	DexEnabled            *bool                       `json:"dexEnabled"`
	DexConfig             string                      `json:"dexConfig"`
	DexConfigSecret       map[string]Value            `json:"dexConfigSecret"`
	IssuerURL             string                      `json:"issuerUrl"`
	ClientID              string                      `json:"clientId"`
	CliClientID           string                      `json:"cliClientId"`
	AdminAccount          *KargoPredefinedAccountData `json:"adminAccount"`
	ViewerAccount         *KargoPredefinedAccountData `json:"viewerAccount"`
	AdditionalScopes      []string                    `json:"additionalScopes"`
	UserAccount           *KargoPredefinedAccountData `json:"userAccount"`
	ProjectCreatorAccount *KargoPredefinedAccountData `json:"projectCreatorAccount"`
}

type Value struct {
	Value *string `json:"value,omitempty"`
}

type KargoIPAllowListEntry struct {
	Ip          string `json:"ip,omitempty"`
	Description string `json:"description,omitempty"`
}

type KargoAgentCustomization struct {
	AutoUpgradeDisabled *bool                  `json:"autoUpgradeDisabled,omitempty"`
	Kustomization       runtime.RawExtension   `json:"kustomization,omitempty"`
	Connectivity        Connectivity           `json:"connectivity,omitempty"`
	CustomCaBundle      string                 `json:"customCaBundle,omitempty"`
	Size                KargoAgentSize         `json:"size,omitempty"`
	AutoscalerConfig    *KargoAutoscalerConfig `json:"autoscalerConfig,omitempty"`
}

type KargoInstanceSpec struct {
	BackendIpAllowListEnabled  *bool                    `json:"backendIpAllowListEnabled,omitempty"`
	IpAllowList                []*KargoIPAllowListEntry `json:"ipAllowList,omitempty"`
	AgentCustomizationDefaults *KargoAgentCustomization `json:"agentCustomizationDefaults,omitempty"`

	GlobalCredentialsNs          []string                 `json:"globalCredentialsNs,omitempty"`
	GlobalServiceAccountNs       []string                 `json:"globalServiceAccountNs,omitempty"`
	AkuityIntelligence           *AkuityIntelligence      `json:"akuityIntelligence,omitempty"`
	GcConfig                     *GarbageCollectorConfig  `json:"gcConfig,omitempty"`
	PromoControllerEnabled       *bool                    `json:"promoControllerEnabled,omitempty"`
	Secrets                      *SecretsManagementConfig `json:"secrets,omitempty"`
	ArgocdUi                     *KargoArgoCDUIConfig     `json:"argocdUi,omitempty"`
	TerminationProtectionEnabled *bool                    `json:"terminationProtectionEnabled,omitempty"`
	TerminationProtectionNotes   *string                  `json:"terminationProtectionNotes,omitempty"`
	Connectivity                 Connectivity             `json:"connectivity,omitempty"`
	McpServer                    *MCPServerConfig         `json:"mcpServer,omitempty"`
	PinnedAgentVersion           *string                  `json:"pinnedAgentVersion,omitempty"`
	LogExport                    *LogExportConfig         `json:"logExport,omitempty"`
}

type KargoArgoCDUIConfig struct {
	IdpGroupsMapping *bool `json:"idpGroupsMapping,omitempty"`
}

type AkuityIntelligence struct {
	AiSupportEngineerEnabled *bool    `json:"aiSupportEngineerEnabled,omitempty"`
	Enabled                  *bool    `json:"enabled,omitempty"`
	AllowedUsernames         []string `json:"allowedUsernames,omitempty"`
	AllowedGroups            []string `json:"allowedGroups,omitempty"`
	ModelVersion             string   `json:"modelVersion,omitempty"`
}

type GarbageCollectorConfig struct {
	MaxRetainedFreight      uint32 `json:"maxRetainedFreight,omitempty"`
	MaxRetainedPromotions   uint32 `json:"maxRetainedPromotions,omitempty"`
	MinFreightDeletionAge   uint32 `json:"minFreightDeletionAge,omitempty"`
	MinPromotionDeletionAge uint32 `json:"minPromotionDeletionAge,omitempty"`
}
