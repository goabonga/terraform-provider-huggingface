terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

# The token comes from the HF_TOKEN environment variable.
provider "huggingface" {}

data "huggingface_whoami" "me" {}

output "type" {
  value = data.huggingface_whoami.me.type
}

output "name" {
  value = data.huggingface_whoami.me.name
}
