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

data "huggingface_organization_member" "member" {
  organization = var.organization
  username     = var.username
}

output "id" {
  value = data.huggingface_organization_member.member.id
}

output "role" {
  value = data.huggingface_organization_member.member.role
}

output "has_fullname" {
  value = data.huggingface_organization_member.member.fullname != ""
}
