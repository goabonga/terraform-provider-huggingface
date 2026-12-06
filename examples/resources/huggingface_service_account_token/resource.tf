resource "huggingface_service_account" "ci" {
  organization = "my-org"
  name         = "ci"
}

resource "huggingface_service_account_token" "deploy" {
  organization       = huggingface_service_account.ci.organization
  service_account_id = huggingface_service_account.ci.account_id
  display_name       = "deploy"
  permissions        = ["repo.content.read", "repo.write"]
}

# The secret of the token, for the secrets of a pipeline.
output "deploy_token" {
  value     = huggingface_service_account_token.deploy.token
  sensitive = true
}
