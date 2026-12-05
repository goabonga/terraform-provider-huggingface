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
  title   = var.title
  private = true
}

variable "note" {
  type    = string
  default = null
}

resource "huggingface_collection_item" "model" {
  collection = huggingface_collection.test.slug
  type       = "model"
  item_id    = "openai-community/gpt2"
  note       = var.note
}

resource "huggingface_collection_item" "paper" {
  collection = huggingface_collection.test.slug
  type       = "paper"
  item_id    = "1706.03762"
}

output "id" {
  value = huggingface_collection_item.model.id
}

output "collection" {
  value = huggingface_collection_item.model.collection
}
