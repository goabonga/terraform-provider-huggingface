data "huggingface_organization_member" "alice" {
  organization = "my-org"
  username     = "alice"
}

output "alice_role" {
  value = data.huggingface_organization_member.alice.role
}
