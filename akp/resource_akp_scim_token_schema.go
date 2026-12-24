package akp

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

const (
	// The server's limits, checked at plan time so a bad value fails before apply.
	scimTokenMaxDescriptionLength = 255
	scimTokenMaxExpireInDays      = 3650
)

func scimTokenSchema() schema.Schema {
	return schema.Schema{
		MarkdownDescription: "Manages a token an identity provider uses to provision users and groups in the organization over SCIM. Configure the provider with `endpoint` as the SCIM base URL and `secret` as the bearer token. An organization can hold two tokens, so that one can be rotated. A token cannot be changed: editing `description` or `expire_in_days` replaces it and issues a new `secret`. Requires the SCIM feature and, except on self-hosted installations, a verified domain.",
		Attributes:          getSCIMTokenAttributes(),
	}
}

func getSCIMTokenAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "SCIM token ID",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"description": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "What the token is for, e.g. the identity provider that uses it",
			Validators: []validator.String{
				stringvalidator.LengthBetween(1, scimTokenMaxDescriptionLength),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"expire_in_days": schema.Int64Attribute{
			Optional:            true,
			MarkdownDescription: "Days from creation until the token expires, at most 3650. Omit for a token that does not expire.",
			Validators: []validator.Int64{
				int64validator.Between(1, scimTokenMaxExpireInDays),
			},
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.RequiresReplace(),
			},
		},
		"secret": schema.StringAttribute{
			Computed:            true,
			Sensitive:           true,
			MarkdownDescription: "The bearer token. Only available on create or after replacement; reads from the API cannot recover it.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"endpoint": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "The organization's SCIM base URL to configure in the identity provider",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"create_time": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "RFC3339 timestamp of token creation",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"expire_time": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "RFC3339 timestamp at which the token expires. Empty for a token that does not expire.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
	}
}
