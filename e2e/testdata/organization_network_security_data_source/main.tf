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

data "huggingface_organization_network_security" "settings" {
  organization = var.organization
}

output "id" {
  value = data.huggingface_organization_network_security.settings.id
}

output "ranges" {
  value = length(data.huggingface_organization_network_security.settings.ip_ranges)
}
