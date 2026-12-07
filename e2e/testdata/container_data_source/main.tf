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

resource "huggingface_container" "data" {
  name        = var.name
  private     = true
  description = "Made by an end-to-end test"
  cdn_regions = [{ provider = "aws", region = "eu" }]
}

data "huggingface_container" "data" {
  namespace = huggingface_container.data.namespace
  name      = huggingface_container.data.name
}

output "same_id" {
  value = data.huggingface_container.data.id == huggingface_container.data.id
}

output "same_url" {
  value = data.huggingface_container.data.url == huggingface_container.data.url
}

output "private" {
  value = data.huggingface_container.data.private
}

output "description" {
  value = data.huggingface_container.data.description
}

output "cdn_regions" {
  value = join(",", [
    for region in data.huggingface_container.data.cdn_regions : "${region.provider}/${region.region}"
  ])
}
