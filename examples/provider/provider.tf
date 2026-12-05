terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

variable "huggingface_token" {
  type      = string
  sensitive = true
}

# Without a token, the provider reads the HF_TOKEN environment variable.
provider "huggingface" {
  token = var.huggingface_token
}
