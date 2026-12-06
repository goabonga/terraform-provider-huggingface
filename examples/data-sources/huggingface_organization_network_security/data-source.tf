data "huggingface_organization_network_security" "this" {
  organization = "my-org"
}

output "allowed_ranges" {
  value = data.huggingface_organization_network_security.this.ip_ranges
}
