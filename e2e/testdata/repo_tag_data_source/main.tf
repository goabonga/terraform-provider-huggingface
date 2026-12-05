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

resource "huggingface_repo" "model" {
  name    = var.name
  private = true
}

resource "huggingface_repo_tag" "release" {
  repo_id = huggingface_repo.model.repo_id
  name    = "v1.0"
}

data "huggingface_repo_tag" "release" {
  repo_id = huggingface_repo_tag.release.repo_id
  name    = huggingface_repo_tag.release.name
}

output "id" {
  value = data.huggingface_repo_tag.release.id
}

output "same_commit" {
  value = data.huggingface_repo_tag.release.target_commit == huggingface_repo_tag.release.target_commit
}
