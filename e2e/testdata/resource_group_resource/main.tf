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

resource "huggingface_resource_group" "group" {
  organization = var.organization
  name         = var.name
  description  = var.description
}

output "id" {
  value = huggingface_resource_group.group.id
}

output "group_id" {
  value = huggingface_resource_group.group.group_id
}

output "name" {
  value = huggingface_resource_group.group.name
}
