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

variable "username" {
  type = string
}

variable "role" {
  type = string
}

resource "huggingface_resource_group" "group" {
  organization = var.organization
  name         = var.name
}

resource "huggingface_resource_group_member" "member" {
  organization      = huggingface_resource_group.group.organization
  resource_group_id = huggingface_resource_group.group.group_id
  username          = var.username
  role              = var.role
}

output "id" {
  value = huggingface_resource_group_member.member.id
}

output "role" {
  value = huggingface_resource_group_member.member.role
}
