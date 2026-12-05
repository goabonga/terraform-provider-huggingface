# The configuration of a model, at one of its releases.
data "huggingface_repo_file" "config" {
  repo_id  = "my-org/my-model"
  revision = "v1.0"
  path     = "config.json"
}

output "hidden_size" {
  value = jsondecode(data.huggingface_repo_file.config.content).hidden_size
}
