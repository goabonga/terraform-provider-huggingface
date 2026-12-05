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

resource "huggingface_repo_trusted_publisher" "ci" {
  repo_id    = huggingface_repo.model.repo_id
  issuer_url = "https://token.actions.githubusercontent.com"
  claims = {
    repository = { value = "tf-e2e/example" }
    ref        = { kind = "prefix", value = "refs/tags/v" }
  }
  permissions = ["repo.content.read"]
}

data "huggingface_repo_trusted_publisher" "ci" {
  repo_id      = huggingface_repo_trusted_publisher.ci.repo_id
  publisher_id = huggingface_repo_trusted_publisher.ci.publisher_id
}

output "same_id" {
  value = data.huggingface_repo_trusted_publisher.ci.id == huggingface_repo_trusted_publisher.ci.id
}

output "issuer_url" {
  value = data.huggingface_repo_trusted_publisher.ci.issuer_url
}

output "ref" {
  value = "${data.huggingface_repo_trusted_publisher.ci.claims["ref"].kind}:${data.huggingface_repo_trusted_publisher.ci.claims["ref"].value}"
}

output "repository" {
  value = "${data.huggingface_repo_trusted_publisher.ci.claims["repository"].kind}:${data.huggingface_repo_trusted_publisher.ci.claims["repository"].value}"
}

output "permissions" {
  value = join(",", data.huggingface_repo_trusted_publisher.ci.permissions)
}
