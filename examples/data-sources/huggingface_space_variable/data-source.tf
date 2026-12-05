# The model a Space managed elsewhere serves.
data "huggingface_space_variable" "model" {
  repo_id = "my-org/my-space"
  key     = "MODEL_ID"
}

output "served_model" {
  value = data.huggingface_space_variable.model.value
}
