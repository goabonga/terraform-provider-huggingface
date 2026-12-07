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

variable "private" {
  type = bool
}

variable "gated" {
  type    = string
  default = null
}

resource "huggingface_repo" "model" {
  name    = var.name
  private = var.private
  gated   = var.gated
}

output "id" {
  value = huggingface_repo.model.id
}

output "repo_id" {
  value = huggingface_repo.model.repo_id
}

output "url" {
  value = huggingface_repo.model.url
}

output "private" {
  value = huggingface_repo.model.private
}

output "gated" {
  value = huggingface_repo.model.gated
}

output "visibility" {
  value = huggingface_repo.model.visibility
}
