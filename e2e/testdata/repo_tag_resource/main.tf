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

variable "tag" {
  type = string
}

variable "message" {
  type    = string
  default = null
}

data "huggingface_repo_branch" "main" {
  repo_id = huggingface_repo.model.repo_id
  name    = "main"
}

resource "huggingface_repo_tag" "test" {
  repo_id = huggingface_repo.model.repo_id
  name    = var.tag
  message = var.message
}

output "id" {
  value = huggingface_repo_tag.test.id
}

output "revision" {
  value = huggingface_repo_tag.test.revision
}

# A tag without a message is at the commit it marks.
output "at_main" {
  value = huggingface_repo_tag.test.target_commit == data.huggingface_repo_branch.main.target_commit
}
