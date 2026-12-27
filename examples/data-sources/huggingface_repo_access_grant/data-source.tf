# Fails unless the user was given the access to the gated model.
data "huggingface_repo_access_grant" "partner" {
  repo_id = "my-org/my-model"
  user    = "some-user"
}

output "partner_grant" {
  value = data.huggingface_repo_access_grant.partner.id
}
