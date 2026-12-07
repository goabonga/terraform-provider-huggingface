# A private bucket of the owner of the token, for training checkpoints.
resource "huggingface_bucket" "checkpoints" {
  name        = "checkpoints"
  private     = true
  description = "Checkpoints of the training runs"
}

# A public bucket of an organization, with the CDN warmed up in Europe and
# in the United States.
resource "huggingface_bucket" "assets" {
  namespace = "my-org"
  name      = "assets"
  cdn_regions = [
    { provider = "aws", region = "eu" },
    { provider = "aws", region = "us" },
  ]
}
