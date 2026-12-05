terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

# The token comes from the HF_TOKEN environment variable.
provider "huggingface" {}

variable "title" {
  type = string
}

variable "description" {
  type    = string
  default = null
}

variable "theme" {
  type    = string
  default = null
}

resource "huggingface_collection" "test" {
  title       = var.title
  description = var.description
  theme       = var.theme
  private     = true
}

output "id" {
  value = huggingface_collection.test.id
}

output "slug" {
  value = huggingface_collection.test.slug
}

output "url" {
  value = huggingface_collection.test.url
}

output "theme" {
  value = huggingface_collection.test.theme
}
