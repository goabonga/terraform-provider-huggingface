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

resource "huggingface_mcp_settings" "tools" {
  spaces = [huggingface_repo.space.repo_id]
}

data "huggingface_mcp_settings" "tools" {
  depends_on = [huggingface_mcp_settings.tools]
}

output "same_spaces" {
  value = data.huggingface_mcp_settings.tools.spaces == huggingface_mcp_settings.tools.spaces
}

output "id" {
  value = data.huggingface_mcp_settings.tools.id
}
