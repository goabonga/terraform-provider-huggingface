resource "huggingface_repo" "space" {
  type = "space"
  name = "my-space"
  sdk  = "gradio"
}

# The Space is also served on a domain of its owner.
resource "huggingface_space_custom_domain" "space" {
  repo_id = huggingface_repo.space.repo_id
  domain  = "demo.example.com"
}

# READY once the DNS of the domain points to the Hub.
output "domain_status" {
  value = huggingface_space_custom_domain.space.status
}
