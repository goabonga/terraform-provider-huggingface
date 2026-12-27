terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

# The token comes from the HF_TOKEN environment variable.
provider "huggingface" {}

variable "spending_limit_cents" {
  type = number
}

resource "huggingface_inference_provider_settings" "settings" {
  spending_limit_cents = var.spending_limit_cents
}

output "id" {
  value = huggingface_inference_provider_settings.settings.id
}

output "spending_limit_cents" {
  value = huggingface_inference_provider_settings.settings.spending_limit_cents
}
