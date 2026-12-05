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

resource "huggingface_collection" "test" {
  title       = var.title
  description = "Made by an end-to-end test"
  private     = true
}

data "huggingface_collection" "test" {
  slug = huggingface_collection.test.slug
}

output "same_id" {
  value = data.huggingface_collection.test.id == huggingface_collection.test.id
}

output "same_url" {
  value = data.huggingface_collection.test.url == huggingface_collection.test.url
}

output "title" {
  value = data.huggingface_collection.test.title
}

output "description" {
  value = data.huggingface_collection.test.description
}

output "private" {
  value = data.huggingface_collection.test.private
}

output "items" {
  value = length(data.huggingface_collection.test.items)
}
