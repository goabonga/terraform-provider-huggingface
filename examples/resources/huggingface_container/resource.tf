# A private container repository of the owner of the token: the images
# are pushed to it afterwards.
resource "huggingface_container" "app" {
  name        = "my-app"
  private     = true
  description = "Image of my application"
}

# A public container repository of an organization, with the CDN warmed up
# in Europe and in the United States.
resource "huggingface_container" "runtime" {
  namespace = "my-org"
  name      = "runtime"
  cdn_regions = [
    { provider = "aws", region = "eu" },
    { provider = "aws", region = "us" },
  ]
}
