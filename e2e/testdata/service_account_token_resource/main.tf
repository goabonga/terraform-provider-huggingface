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

variable "name" {
  type = string
}

variable "display_name" {
  type = string
}

variable "permissions" {
  type = set(string)
}

resource "huggingface_service_account" "account" {
  organization = var.organization
  name         = var.name
}

resource "huggingface_service_account_token" "token" {
  organization       = huggingface_service_account.account.organization
  service_account_id = huggingface_service_account.account.account_id
  display_name       = var.display_name
  permissions        = var.permissions
}

output "token_id" {
  value = huggingface_service_account_token.token.token_id
}

output "token" {
  value     = huggingface_service_account_token.token.token
  sensitive = true
}

output "permissions" {
  value = join(",", sort(huggingface_service_account_token.token.permissions))
}
