resource "huggingface_collection" "models" {
  title = "Production models"
}

resource "huggingface_repo" "model" {
  name = "my-model"
}

# A model this configuration manages.
resource "huggingface_collection_item" "model" {
  collection = huggingface_collection.models.slug
  type       = "model"
  item_id    = huggingface_repo.model.repo_id
  note       = "Serves the search"
}

# The paper it implements, by its arXiv identifier.
resource "huggingface_collection_item" "paper" {
  collection = huggingface_collection.models.slug
  type       = "paper"
  item_id    = "1706.03762"
}
