resource "huggingface_repo" "space" {
  type = "space"
  name = "my-space"
  sdk  = "docker"
}

resource "huggingface_space_variable" "model" {
  repo_id     = huggingface_repo.space.repo_id
  key         = "MODEL_ID"
  value       = "openai-community/gpt2"
  description = "Model the Space serves"
}
