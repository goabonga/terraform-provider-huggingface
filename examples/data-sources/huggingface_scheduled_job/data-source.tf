data "huggingface_scheduled_job" "report" {
  namespace = "my-org"
  job_id    = "6b1489e35f905d98005d0042"
}

output "report_schedule" {
  value = data.huggingface_scheduled_job.report.schedule
}
