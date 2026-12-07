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

variable "mount_path" {
  type = string
}

resource "huggingface_repo" "space" {
  type    = "space"
  name    = var.name
  sdk     = "docker"
  private = true
}

resource "huggingface_repo" "model" {
  name    = var.name
  private = true
}

resource "huggingface_bucket" "data" {
  name    = var.name
  private = true
}

resource "huggingface_space_volumes" "test" {
  repo_id = huggingface_repo.space.repo_id
  volumes = [
    {
      type       = "bucket"
      source     = huggingface_bucket.data.id
      mount_path = var.mount_path
    },
    {
      type       = "model"
      source     = huggingface_repo.model.repo_id
      mount_path = "/models/demo"
    },
  ]
}

output "id" {
  value = huggingface_space_volumes.test.id
}

output "mount_path" {
  value = huggingface_space_volumes.test.volumes[0].mount_path
}

output "bucket_read_only" {
  value = huggingface_space_volumes.test.volumes[0].read_only
}

output "model_read_only" {
  value = huggingface_space_volumes.test.volumes[1].read_only
}
