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

resource "huggingface_repo" "kernel" {
  type    = "kernel"
  name    = var.name
  private = true
}

resource "huggingface_repo_file" "readme" {
  repo_type = huggingface_repo.kernel.type
  repo_id   = huggingface_repo.kernel.repo_id
  path      = "README.md"
  content   = "# Made by an end-to-end test\n"
}

output "id" {
  value = huggingface_repo.kernel.id
}

output "repo_id" {
  value = huggingface_repo.kernel.repo_id
}

output "url" {
  value = huggingface_repo.kernel.url
}

output "private" {
  value = huggingface_repo.kernel.private
}
