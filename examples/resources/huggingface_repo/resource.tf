# A private model in the namespace of the owner of the token.
resource "huggingface_repo" "model" {
  name    = "my-model"
  private = true
}

# A dataset owned by an organization.
resource "huggingface_repo" "dataset" {
  type      = "dataset"
  namespace = "my-org"
  name      = "my-dataset"
}

# A Space needs an SDK.
resource "huggingface_repo" "space" {
  type = "space"
  name = "my-space"
  sdk  = "gradio"
}
