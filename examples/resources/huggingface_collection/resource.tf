resource "huggingface_collection" "models" {
  namespace   = "my-org"
  title       = "Production models"
  description = "The models our services run"
  theme       = "green"
}

output "collection_url" {
  value = huggingface_collection.models.url
}
