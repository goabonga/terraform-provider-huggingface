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

variable "content" {
  type = string
}

variable "commit_message" {
  type    = string
  default = null
}

resource "huggingface_repo_file" "notes" {
  repo_id        = huggingface_repo.model.repo_id
  path           = "docs/notes.md"
  content        = var.content
  commit_message = var.commit_message
}

# The commit of the default branch after the file.
data "huggingface_repo_branch" "main" {
  repo_id    = huggingface_repo.model.repo_id
  name       = "main"
  depends_on = [huggingface_repo_file.notes]
}

output "id" {
  value = huggingface_repo_file.notes.id
}

output "blob_id" {
  value = huggingface_repo_file.notes.blob_id
}

output "commit" {
  value = data.huggingface_repo_branch.main.target_commit
}
