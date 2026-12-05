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

variable "schedule" {
  type = string
}

variable "labels" {
  type    = map(string)
  default = null
}

# The job never runs: it is suspended, and scheduled on a 29th of February.
resource "huggingface_scheduled_job" "job" {
  docker_image    = "ubuntu:24.04"
  flavor          = "cpu-basic"
  schedule        = var.schedule
  suspended       = true
  command         = ["echo", var.name]
  arguments       = ["done"]
  environment     = { MODE = "test" }
  secrets         = { TOKEN = "not-a-secret" }
  timeout_seconds = 60
  labels          = var.labels
}

output "id" {
  value = huggingface_scheduled_job.job.id
}

output "job_id" {
  value = huggingface_scheduled_job.job.job_id
}

output "schedule" {
  value = huggingface_scheduled_job.job.schedule
}
