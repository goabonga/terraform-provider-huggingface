terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

# The token comes from the HF_TOKEN environment variable.
provider "huggingface" {}

variable "organization" {
  type = string
}

variable "keep_repos_metadata_visible" {
  type = bool
}

resource "huggingface_organization_network_security" "settings" {
  organization                = var.organization
  keep_repos_metadata_visible = var.keep_repos_metadata_visible
}

output "id" {
  value = huggingface_organization_network_security.settings.id
}

output "settings" {
  value = join(" ", [
    huggingface_organization_network_security.settings.enforce_auth,
    huggingface_organization_network_security.settings.enforce_ip_restriction,
    huggingface_organization_network_security.settings.high_rate_limits,
    huggingface_organization_network_security.settings.keep_repos_metadata_visible,
    length(huggingface_organization_network_security.settings.ip_ranges),
  ])
}
