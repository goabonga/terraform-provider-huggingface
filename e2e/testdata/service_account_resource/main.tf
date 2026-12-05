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

variable "description" {
  type    = string
  default = null
}

resource "huggingface_service_account" "account" {
  organization = var.organization
  name         = var.name
  description  = var.description
}

output "id" {
  value = huggingface_service_account.account.id
}

output "account_id" {
  value = huggingface_service_account.account.account_id
}

output "name" {
  value = huggingface_service_account.account.name
}

output "has_username" {
  value = huggingface_service_account.account.username != ""
}
