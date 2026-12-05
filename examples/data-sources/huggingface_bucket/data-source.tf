data "huggingface_bucket" "assets" {
  namespace = "my-org"
  name      = "assets"
}

output "assets_url" {
  value = data.huggingface_bucket.assets.url
}
