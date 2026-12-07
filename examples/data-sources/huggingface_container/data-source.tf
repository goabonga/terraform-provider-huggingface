data "huggingface_container" "runtime" {
  namespace = "my-org"
  name      = "runtime"
}

output "runtime_url" {
  value = data.huggingface_container.runtime.url
}
