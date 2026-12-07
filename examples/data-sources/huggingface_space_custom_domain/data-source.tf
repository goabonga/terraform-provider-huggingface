# The custom domain of a Space managed elsewhere.
data "huggingface_space_custom_domain" "current" {
  repo_id = "my-org/my-space"
}

output "served_on_its_domain" {
  value = data.huggingface_space_custom_domain.current.status == "READY"
}
