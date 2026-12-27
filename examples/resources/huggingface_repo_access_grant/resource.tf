# A model whose users ask for the access, which an owner accepts.
resource "huggingface_repo" "model" {
  name  = "my-model"
  gated = "manual"
}

# A user who gets the access without asking for it.
resource "huggingface_repo_access_grant" "partner" {
  repo_id = huggingface_repo.model.repo_id
  user    = "some-user"
}

# The same for a gated dataset that exists already.
resource "huggingface_repo_access_grant" "reviewer" {
  repo_type = "dataset"
  repo_id   = "my-org/my-dataset"
  user      = "some-user"
}
