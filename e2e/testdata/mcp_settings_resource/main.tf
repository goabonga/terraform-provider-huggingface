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

resource "huggingface_repo" "space" {
  type    = "space"
  name    = var.name
  private = true
  sdk     = "docker"
}

variable "offered" {
  type    = bool
  default = true
}

resource "huggingface_mcp_settings" "tools" {
  spaces = var.offered ? [huggingface_repo.space.repo_id] : []
}

output "id" {
  value = huggingface_mcp_settings.tools.id
}

output "spaces" {
  value = join(",", huggingface_mcp_settings.tools.spaces)
}

output "repo_id" {
  value = huggingface_repo.space.repo_id
}
