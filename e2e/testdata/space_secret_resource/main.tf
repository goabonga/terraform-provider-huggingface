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

resource "huggingface_repo" "space" {
  type    = "space"
  name    = var.name
  sdk     = "docker"
  private = true
}


variable "value" {
  type      = string
  sensitive = true
}

resource "huggingface_space_secret" "api_key" {
  repo_id     = huggingface_repo.space.repo_id
  key         = "API_KEY"
  value       = var.value
  description = "Key of the upstream API"
}

output "id" {
  value = huggingface_space_secret.api_key.id
}
