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


data "huggingface_space_hardware" "current" {
  repo_id = huggingface_repo.space.repo_id
}

output "flavor" {
  value = data.huggingface_space_hardware.current.flavor
}
