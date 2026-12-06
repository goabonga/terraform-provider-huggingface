data "huggingface_service_account" "ci" {
  organization = "my-org"
  account_id   = "6b1489e35f905d98005d0042"
}

output "ci_username" {
  value = data.huggingface_service_account.ci.username
}
