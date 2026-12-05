data "huggingface_resource_group" "research" {
  organization = "my-org"
  group_id     = "6b1489e35f905d98005d0042"
}

output "research_name" {
  value = data.huggingface_resource_group.research.name
}
