terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

# The token comes from the HF_TOKEN environment variable.
provider "huggingface" {}

# A public kernel nobody here manages.
data "huggingface_repo" "kernel" {
  type      = "kernel"
  namespace = "kernels-community"
  name      = "flash-attn3"
}

data "huggingface_repo_branch" "main" {
  repo_type = "kernel"
  repo_id   = data.huggingface_repo.kernel.repo_id
  name      = "main"
}

data "huggingface_repo_file" "readme" {
  repo_type = "kernel"
  repo_id   = data.huggingface_repo.kernel.repo_id
  path      = "README.md"
}

output "id" {
  value = data.huggingface_repo.kernel.id
}

output "url" {
  value = data.huggingface_repo.kernel.url
}

output "private" {
  value = data.huggingface_repo.kernel.private
}

output "has_commit" {
  value = length(data.huggingface_repo_branch.main.target_commit) == 40
}

output "has_readme" {
  value = length(data.huggingface_repo_file.readme.content) > 0
}
