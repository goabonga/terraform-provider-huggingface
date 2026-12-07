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

# A gated model: its users ask for the access, which an owner accepts.
resource "huggingface_repo" "gated" {
  name  = "my-gated-model"
  gated = "manual"
}

# A dataset nobody opens a discussion or a pull request on.
resource "huggingface_repo" "closed" {
  type                 = "dataset"
  name                 = "my-closed-dataset"
  discussions_disabled = true
}

# A Space needs an SDK.
resource "huggingface_repo" "space" {
  type = "space"
  name = "my-space"
  sdk  = "gradio"
}
