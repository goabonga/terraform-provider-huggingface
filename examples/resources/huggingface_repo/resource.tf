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

# A Space needs an SDK.
resource "huggingface_repo" "space" {
  type = "space"
  name = "my-space"
  sdk  = "gradio"
}

# A protected Space: everyone uses it, its files stay private.
resource "huggingface_repo" "protected" {
  type       = "space"
  name       = "my-protected-space"
  sdk        = "gradio"
  visibility = "protected"
}
