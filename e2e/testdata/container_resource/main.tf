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

variable "description" {
  type    = string
  default = null
}

resource "huggingface_container" "data" {
  name        = var.name
  private     = true
  description = var.description
}

output "id" {
  value = huggingface_container.data.id
}

output "url" {
  value = huggingface_container.data.url
}

output "description" {
  value = huggingface_container.data.description == null ? "none" : huggingface_container.data.description
}
