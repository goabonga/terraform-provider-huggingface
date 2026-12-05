# A private bucket of the owner of the token, for training checkpoints.
resource "huggingface_bucket" "checkpoints" {
  name        = "checkpoints"
  private     = true
  description = "Checkpoints of the training runs"
}

# A public bucket of an organization.
resource "huggingface_bucket" "assets" {
  namespace = "my-org"
  name      = "assets"
}
