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
  type = string
}

resource "huggingface_space_variable" "model" {
  repo_id     = huggingface_repo.space.repo_id
  key         = "MODEL_ID"
  value       = var.value
  description = "Model the Space serves"
}

output "id" {
  value = huggingface_space_variable.model.id
}

output "value" {
  value = huggingface_space_variable.model.value
}
