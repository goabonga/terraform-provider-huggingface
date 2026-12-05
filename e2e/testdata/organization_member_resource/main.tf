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

variable "username" {
  type = string
}

variable "role" {
  type = string
}

resource "huggingface_organization_member" "member" {
  organization = var.organization
  username     = var.username
  role         = var.role
}

output "id" {
  value = huggingface_organization_member.member.id
}

output "role" {
  value = huggingface_organization_member.member.role
}
