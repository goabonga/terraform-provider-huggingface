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

resource "huggingface_repo" "dataset" {
  type    = "dataset"
  name    = var.name
  private = true
  gated   = "manual"

  discussions_disabled = true
}

data "huggingface_repo" "dataset" {
  type      = "dataset"
  namespace = huggingface_repo.dataset.namespace
  name      = huggingface_repo.dataset.name
}

# A public model nobody here manages.
data "huggingface_repo" "gpt2" {
  namespace = "openai-community"
  name      = "gpt2"
}

output "same_id" {
  value = data.huggingface_repo.dataset.id == huggingface_repo.dataset.id
}

output "same_url" {
  value = data.huggingface_repo.dataset.url == huggingface_repo.dataset.url
}

output "private" {
  value = data.huggingface_repo.dataset.private
}

output "gated" {
  value = data.huggingface_repo.dataset.gated
}

output "discussions_disabled" {
  value = data.huggingface_repo.dataset.discussions_disabled
}

output "gpt2_discussions_disabled" {
  value = data.huggingface_repo.gpt2.discussions_disabled
}

output "gpt2_id" {
  value = data.huggingface_repo.gpt2.id
}

output "gpt2_private" {
  value = data.huggingface_repo.gpt2.private
}
