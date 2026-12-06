resource "huggingface_service_account" "ci" {
  organization = "my-org"
  name         = "ci"
  description  = "Uploads the models from the pipelines"
}
