# A collection curated elsewhere, by the end of the address of its page.
data "huggingface_collection" "models" {
  slug = "my-org/production-models-6b1407bd1caa2fabe345c93c"
}

# The models it holds.
output "production_models" {
  value = [for item in data.huggingface_collection.models.items : item.item_id if item.type == "model"]
}
