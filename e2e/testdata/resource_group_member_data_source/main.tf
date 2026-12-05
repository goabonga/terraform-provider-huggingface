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

resource "huggingface_resource_group" "group" {
  organization = var.organization
  name         = var.name
}

resource "huggingface_resource_group_member" "member" {
  organization      = huggingface_resource_group.group.organization
  resource_group_id = huggingface_resource_group.group.group_id
  username          = var.username
  role              = "read"
}

data "huggingface_resource_group_member" "member" {
  organization      = huggingface_resource_group_member.member.organization
  resource_group_id = huggingface_resource_group_member.member.resource_group_id
  username          = huggingface_resource_group_member.member.username
}

output "same_id" {
  value = data.huggingface_resource_group_member.member.id == huggingface_resource_group_member.member.id
}

output "role" {
  value = data.huggingface_resource_group_member.member.role
}
