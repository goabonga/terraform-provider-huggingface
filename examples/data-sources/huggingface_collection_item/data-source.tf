# The note a collection curated elsewhere gives to a model.
data "huggingface_collection_item" "gpt2" {
  collection = "my-org/production-models-6b1407bd1caa2fabe345c93c"
  type       = "model"
  item_id    = "openai-community/gpt2"
}

output "note" {
  value = data.huggingface_collection_item.gpt2.note
}
