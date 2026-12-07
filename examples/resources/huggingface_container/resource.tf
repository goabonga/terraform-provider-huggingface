# A private container repository of the owner of the token: the images
# are pushed to it afterwards.
resource "huggingface_container" "app" {
  name        = "my-app"
  private     = true
  description = "Image of my application"
}

# A public container repository of an organization.
resource "huggingface_container" "runtime" {
  namespace = "my-org"
  name      = "runtime"
}
