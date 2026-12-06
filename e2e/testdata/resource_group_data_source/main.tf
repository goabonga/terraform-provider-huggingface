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

resource "huggingface_resource_group" "group" {
  organization = var.organization
  name         = var.name
  description  = "Made by an end-to-end test"
}

data "huggingface_resource_group" "group" {
  organization = huggingface_resource_group.group.organization
  group_id     = huggingface_resource_group.group.group_id
}

output "same_id" {
  value = data.huggingface_resource_group.group.id == huggingface_resource_group.group.id
}

output "name" {
  value = data.huggingface_resource_group.group.name
}

output "description" {
  value = data.huggingface_resource_group.group.description
}
