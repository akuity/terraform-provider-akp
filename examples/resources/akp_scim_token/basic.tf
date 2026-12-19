// Token for an identity provider to provision users and groups over SCIM.
// `secret` is only returned on create. A token cannot be edited: changing
// `description` or `expire_in_days` replaces it and issues a new secret.
resource "akp_scim_token" "okta" {
  description    = "Okta provisioning"
  expire_in_days = 365
}

// Configure these two values in the identity provider.
output "scim_base_url" {
  value = akp_scim_token.okta.endpoint
}

output "scim_bearer_token" {
  value     = akp_scim_token.okta.secret
  sensitive = true
}
