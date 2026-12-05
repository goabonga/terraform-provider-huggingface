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


resource "huggingface_space_variable" "model" {
  repo_id     = huggingface_repo.space.repo_id
  key         = "MODEL_ID"
  value       = "openai-community/gpt2"
  description = "Model the Space serves"
}

data "huggingface_space_variable" "model" {
  repo_id = huggingface_space_variable.model.repo_id
  key     = huggingface_space_variable.model.key
}

output "value" {
  value = data.huggingface_space_variable.model.value
}

output "description" {
  value = data.huggingface_space_variable.model.description
}
