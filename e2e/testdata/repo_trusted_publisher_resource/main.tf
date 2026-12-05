terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

# The token comes from the HF_TOKEN environment variable.
provider "huggingface" {}

variable "name" {
  type = string
}

resource "huggingface_repo" "model" {
  name    = var.name
  private = true
}

variable "permissions" {
  type    = set(string)
  default = null
}

resource "huggingface_repo_trusted_publisher" "ci" {
  repo_id    = huggingface_repo.model.repo_id
  issuer_url = "https://token.actions.githubusercontent.com"
  claims = {
    repository = { value = "tf-e2e/example" }
    ref        = { kind = "prefix", value = "refs/tags/v" }
  }
  permissions = var.permissions
}

output "id" {
  value = huggingface_repo_trusted_publisher.ci.id
}

output "publisher_id" {
  value = huggingface_repo_trusted_publisher.ci.publisher_id
}

output "permissions" {
  value = join(",", huggingface_repo_trusted_publisher.ci.permissions)
}
