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

resource "huggingface_repo_branch" "dev" {
  repo_id = huggingface_repo.model.repo_id
  name    = "dev"
}

data "huggingface_repo_branch" "dev" {
  repo_id = huggingface_repo_branch.dev.repo_id
  name    = huggingface_repo_branch.dev.name
}

# The default branch, which nothing manages.
data "huggingface_repo_branch" "main" {
  repo_id = huggingface_repo.model.repo_id
  name    = "main"
}

output "same_commit" {
  value = data.huggingface_repo_branch.dev.target_commit == huggingface_repo_branch.dev.target_commit
}

output "at_main" {
  value = data.huggingface_repo_branch.dev.target_commit == data.huggingface_repo_branch.main.target_commit
}

output "main_commit" {
  value = data.huggingface_repo_branch.main.target_commit
}
