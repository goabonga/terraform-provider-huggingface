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

resource "huggingface_collection_item" "dataset" {
  collection = huggingface_collection.test.slug
  type       = "dataset"
  item_id    = "nyu-mll/glue"
  note       = "A benchmark"
}

data "huggingface_collection_item" "dataset" {
  collection = huggingface_collection_item.dataset.collection
  type       = huggingface_collection_item.dataset.type
  item_id    = huggingface_collection_item.dataset.item_id
}

# The collection lists it too.
data "huggingface_collection" "test" {
  slug       = huggingface_collection.test.slug
  depends_on = [huggingface_collection_item.dataset]
}

output "same_id" {
  value = data.huggingface_collection_item.dataset.id == huggingface_collection_item.dataset.id
}

output "note" {
  value = data.huggingface_collection_item.dataset.note
}

output "position" {
  value = data.huggingface_collection_item.dataset.position
}

output "items" {
  value = join(",", [for item in data.huggingface_collection.test.items : "${item.type}:${item.item_id}:${item.note}"])
}
