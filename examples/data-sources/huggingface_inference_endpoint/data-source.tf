data "huggingface_inference_endpoint" "classifier" {
  namespace = "my-org"
  name      = "classifier"
}

output "classifier_url" {
  value = data.huggingface_inference_endpoint.classifier.url
}
