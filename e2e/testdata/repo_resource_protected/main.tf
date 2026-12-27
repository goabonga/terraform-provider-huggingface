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

variable "visibility" {
  type = string
}

# A Space that is never public: it is protected or private.
resource "huggingface_repo" "space" {
  type       = "space"
  name       = var.name
  sdk        = "docker"
  visibility = var.visibility
}

output "private" {
  value = huggingface_repo.space.private
}

output "visibility" {
  value = huggingface_repo.space.visibility
}
