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

resource "huggingface_repo" "space" {
  type    = "space"
  name    = var.name
  sdk     = "docker"
  private = true
}

resource "huggingface_bucket" "data" {
  name    = var.name
  private = true
}

resource "huggingface_space_volumes" "space" {
  repo_id = huggingface_repo.space.repo_id
  volumes = [{
    type       = "bucket"
    source     = huggingface_bucket.data.id
    mount_path = "/data"
    path       = "cache"
  }]
}

data "huggingface_space_volumes" "current" {
  repo_id = huggingface_space_volumes.space.repo_id
}

output "same_source" {
  value = data.huggingface_space_volumes.current.volumes[0].source == huggingface_bucket.data.id
}

output "count" {
  value = length(data.huggingface_space_volumes.current.volumes)
}

output "mount_path" {
  value = data.huggingface_space_volumes.current.volumes[0].mount_path
}

output "path" {
  value = data.huggingface_space_volumes.current.volumes[0].path
}

output "read_only" {
  value = data.huggingface_space_volumes.current.volumes[0].read_only
}
