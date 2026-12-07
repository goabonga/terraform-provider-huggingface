# A model that exists already on the Hub.
data "huggingface_repo" "gpt2" {
  namespace = "openai-community"
  name      = "gpt2"
}

# A kernel of the community.
data "huggingface_repo" "kernel" {
  type      = "kernel"
  namespace = "kernels-community"
  name      = "flash-attn3"
}

# A Space, to give it a variable without managing the Space itself.
data "huggingface_repo" "space" {
  type      = "space"
  namespace = "my-org"
  name      = "my-space"
}

output "space_url" {
  value = data.huggingface_repo.space.url
}
