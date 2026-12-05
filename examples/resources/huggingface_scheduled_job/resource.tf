variable "report_token" {
  type      = string
  sensitive = true
}

# A report every Monday at 9:00 UTC. Every run is billed for the time it
# takes on its hardware.
resource "huggingface_scheduled_job" "report" {
  docker_image    = "python:3.12"
  flavor          = "cpu-basic"
  schedule        = "0 9 * * 1"
  command         = ["python", "-c"]
  arguments       = ["print('weekly report')"]
  environment     = { REPORT_FORMAT = "markdown" }
  secrets         = { HF_TOKEN = var.report_token }
  timeout_seconds = 600
  labels          = { team = "ml" }
}

# The image of a Space, every night, paused for now.
resource "huggingface_scheduled_job" "nightly" {
  namespace = "my-org"
  space_id  = "my-org/my-space"
  flavor    = "cpu-upgrade"
  schedule  = "@daily"
  suspended = true
}
