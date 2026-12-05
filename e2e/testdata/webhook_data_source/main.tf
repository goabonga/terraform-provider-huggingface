terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

# The token comes from the HF_TOKEN environment variable.
provider "huggingface" {}

resource "huggingface_webhook" "hook" {
  url = "https://example.com/tf-e2e"
  watched = [
    { type = "model", name = "openai-community/gpt2" },
    { type = "dataset", name = "nyu-mll/glue" },
  ]
  domains  = ["repo", "discussion"]
  secret   = "s3cr3t"
  disabled = true
}

data "huggingface_webhook" "hook" {
  id = huggingface_webhook.hook.id
}

output "url" {
  value = data.huggingface_webhook.hook.url
}

output "watched" {
  value = join(",", sort([for w in data.huggingface_webhook.hook.watched : "${w.type}:${w.name}"]))
}

output "domains" {
  value = join(",", sort(data.huggingface_webhook.hook.domains))
}

output "has_secret" {
  value = data.huggingface_webhook.hook.has_secret
}

output "disabled" {
  value = data.huggingface_webhook.hook.disabled
}
