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

variable "branch" {
  type = string
}

resource "huggingface_repo_branch" "test" {
  repo_id = huggingface_repo.model.repo_id
  name    = var.branch
}

output "id" {
  value = huggingface_repo_branch.test.id
}

output "starting_point" {
  value = huggingface_repo_branch.test.starting_point
}

output "target_commit" {
  value = huggingface_repo_branch.test.target_commit
}
