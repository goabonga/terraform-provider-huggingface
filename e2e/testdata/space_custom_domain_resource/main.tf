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

variable "domain" {
  type = string
}

resource "huggingface_repo" "space" {
  type    = "space"
  name    = var.name
  sdk     = "docker"
  private = true
}

# A domain nobody points to the Hub: it stays pending.
resource "huggingface_space_custom_domain" "test" {
  repo_id = huggingface_repo.space.repo_id
  domain  = var.domain
}

output "id" {
  value = huggingface_space_custom_domain.test.id
}

output "domain" {
  value = huggingface_space_custom_domain.test.domain
}

output "status" {
  value = huggingface_space_custom_domain.test.status
}
