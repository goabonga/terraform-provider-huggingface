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

variable "description" {
  type    = string
  default = null
}

variable "cdn_regions" {
  type = list(object({
    provider = string
    region   = string
  }))
  default = null
}

resource "huggingface_bucket" "data" {
  name        = var.name
  private     = true
  description = var.description
  cdn_regions = var.cdn_regions
}

output "id" {
  value = huggingface_bucket.data.id
}

output "url" {
  value = huggingface_bucket.data.url
}

output "description" {
  value = huggingface_bucket.data.description == null ? "none" : huggingface_bucket.data.description
}

output "cdn_regions" {
  value = length(huggingface_bucket.data.cdn_regions) == 0 ? "none" : join(",", sort([
    for region in huggingface_bucket.data.cdn_regions : "${region.provider}/${region.region}"
  ]))
}
