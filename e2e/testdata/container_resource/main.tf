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

resource "huggingface_container" "data" {
  name        = var.name
  private     = true
  description = var.description
  cdn_regions = var.cdn_regions
}

output "id" {
  value = huggingface_container.data.id
}

output "url" {
  value = huggingface_container.data.url
}

output "description" {
  value = huggingface_container.data.description == null ? "none" : huggingface_container.data.description
}

output "cdn_regions" {
  value = length(huggingface_container.data.cdn_regions) == 0 ? "none" : join(",", sort([
    for region in huggingface_container.data.cdn_regions : "${region.provider}/${region.region}"
  ]))
}
