variable "api_key" {
  type      = string
  sensitive = true
}

resource "huggingface_repo" "space" {
  type = "space"
  name = "my-space"
  sdk  = "docker"
}

# The value is stored in the state: keep the state private.
resource "huggingface_space_secret" "api_key" {
  repo_id     = huggingface_repo.space.repo_id
  key         = "API_KEY"
  value       = var.api_key
  description = "Key of the upstream API"
}
