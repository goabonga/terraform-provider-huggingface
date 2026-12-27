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

resource "huggingface_bucket" "data" {
  name        = var.name
  private     = true
  description = "Made by an end-to-end test"
  cdn_regions = [{ provider = "aws", region = "eu" }]
}

data "huggingface_bucket" "data" {
  namespace = huggingface_bucket.data.namespace
  name      = huggingface_bucket.data.name
}

output "same_id" {
  value = data.huggingface_bucket.data.id == huggingface_bucket.data.id
}

output "same_url" {
  value = data.huggingface_bucket.data.url == huggingface_bucket.data.url
}

output "private" {
  value = data.huggingface_bucket.data.private
}

output "description" {
  value = data.huggingface_bucket.data.description
}

output "cdn_regions" {
  value = join(",", [
    for region in data.huggingface_bucket.data.cdn_regions : "${region.provider}/${region.region}"
  ])
}
