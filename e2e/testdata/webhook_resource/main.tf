terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

# The token comes from the HF_TOKEN environment variable.
provider "huggingface" {}

variable "url" {
  type = string
}

variable "domains" {
  type = set(string)
}

variable "secret" {
  type      = string
  sensitive = true
  default   = null
}

variable "disabled" {
  type = bool
}

# The address is never called: nothing happens to the watched model during
# the test, and a webhook of the user alone would see every change of it.
resource "huggingface_webhook" "hook" {
  url = var.url
  watched = [
    { type = "model", name = "openai-community/gpt2" },
  ]
  domains  = var.domains
  secret   = var.secret
  disabled = var.disabled
}

output "id" {
  value = huggingface_webhook.hook.id
}

output "url" {
  value = huggingface_webhook.hook.url
}

output "disabled" {
  value = huggingface_webhook.hook.disabled
}
