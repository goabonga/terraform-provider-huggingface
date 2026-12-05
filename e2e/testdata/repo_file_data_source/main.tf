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

resource "huggingface_repo_file" "config" {
  repo_id = huggingface_repo.model.repo_id
  path    = "config.json"
  content = jsonencode({ hidden_size = 768, name = "é" })
}

data "huggingface_repo_file" "config" {
  repo_id = huggingface_repo_file.config.repo_id
  path    = huggingface_repo_file.config.path
}

# A file of a public model nobody here manages.
data "huggingface_repo_file" "gpt2" {
  repo_id = "openai-community/gpt2"
  path    = "config.json"
}

output "same_content" {
  value = data.huggingface_repo_file.config.content == huggingface_repo_file.config.content
}

output "same_blob" {
  value = data.huggingface_repo_file.config.blob_id == huggingface_repo_file.config.blob_id
}

output "hidden_size" {
  value = jsondecode(data.huggingface_repo_file.config.content).hidden_size
}

output "gpt2_model_type" {
  value = jsondecode(data.huggingface_repo_file.gpt2.content).model_type
}
