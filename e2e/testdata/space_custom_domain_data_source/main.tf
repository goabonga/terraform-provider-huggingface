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

resource "huggingface_space_custom_domain" "space" {
  repo_id = huggingface_repo.space.repo_id
  domain  = "${var.name}.example.com"
}

data "huggingface_space_custom_domain" "current" {
  repo_id = huggingface_space_custom_domain.space.repo_id
}

output "domain" {
  value = data.huggingface_space_custom_domain.current.domain
}

output "has_status" {
  value = data.huggingface_space_custom_domain.current.status != null
}
