terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

# The token comes from the HF_TOKEN environment variable.
provider "huggingface" {}

variable "name" {
  type = string
}

data "huggingface_whoami" "me" {}

resource "huggingface_repo" "data" {
  type    = "dataset"
  name    = var.name
  private = true
  gated   = "auto"
}

resource "huggingface_repo_access_grant" "me" {
  repo_type = huggingface_repo.data.type
  repo_id   = huggingface_repo.data.repo_id
  user      = data.huggingface_whoami.me.name
}

data "huggingface_repo_access_grant" "me" {
  repo_type = huggingface_repo_access_grant.me.repo_type
  repo_id   = huggingface_repo_access_grant.me.repo_id
  user      = huggingface_repo_access_grant.me.user
}

output "same_id" {
  value = data.huggingface_repo_access_grant.me.id == huggingface_repo_access_grant.me.id
}

output "repo_type" {
  value = data.huggingface_repo_access_grant.me.repo_type
}
