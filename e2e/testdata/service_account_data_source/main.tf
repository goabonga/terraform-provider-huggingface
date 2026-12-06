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

resource "huggingface_service_account" "account" {
  organization = var.organization
  name         = var.name
  description  = "Made by an end-to-end test"
}

data "huggingface_service_account" "account" {
  organization = huggingface_service_account.account.organization
  account_id   = huggingface_service_account.account.account_id
}

output "same_id" {
  value = data.huggingface_service_account.account.id == huggingface_service_account.account.id
}

output "same_username" {
  value = data.huggingface_service_account.account.username == huggingface_service_account.account.username
}

output "name" {
  value = data.huggingface_service_account.account.name
}

output "description" {
  value = data.huggingface_service_account.account.description
}
