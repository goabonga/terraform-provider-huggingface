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

variable "discussions_disabled" {
  type    = bool
  default = false
}

resource "huggingface_repo" "model" {
  name                 = var.name
  private              = var.private
  gated                = var.gated
  discussions_disabled = var.discussions_disabled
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

output "discussions_disabled" {
  value = huggingface_repo.model.discussions_disabled
}
