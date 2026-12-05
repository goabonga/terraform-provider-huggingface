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

# The job never runs: it is suspended, and scheduled on a 29th of February.
resource "huggingface_scheduled_job" "job" {
  docker_image    = "ubuntu:24.04"
  flavor          = "cpu-basic"
  schedule        = "0 0 29 2 *"
  suspended       = true
  command         = ["echo", var.name]
  environment     = { MODE = "test" }
  secrets         = { TOKEN = "not-a-secret" }
  timeout_seconds = 60
  labels          = { purpose = "tf-e2e" }
}

data "huggingface_scheduled_job" "job" {
  namespace = huggingface_scheduled_job.job.namespace
  job_id    = huggingface_scheduled_job.job.job_id
}

output "same_id" {
  value = data.huggingface_scheduled_job.job.id == huggingface_scheduled_job.job.id
}

output "job" {
  value = join(" ", [
    data.huggingface_scheduled_job.job.docker_image,
    data.huggingface_scheduled_job.job.flavor,
    data.huggingface_scheduled_job.job.schedule,
    data.huggingface_scheduled_job.job.suspended,
    data.huggingface_scheduled_job.job.concurrency,
    data.huggingface_scheduled_job.job.timeout_seconds,
    data.huggingface_scheduled_job.job.environment["MODE"],
    data.huggingface_scheduled_job.job.labels["purpose"],
    join(",", data.huggingface_scheduled_job.job.secret_names),
    data.huggingface_scheduled_job.job.command[0],
    data.huggingface_scheduled_job.job.space_id == null ? "no-space" : "space",
  ])
}
