data "huggingface_resource_group_member" "alice" {
  organization      = "my-org"
  resource_group_id = "6b1489e35f905d98005d0042"
  username          = "alice"
}

output "alice_role" {
  value = data.huggingface_resource_group_member.alice.role
}
