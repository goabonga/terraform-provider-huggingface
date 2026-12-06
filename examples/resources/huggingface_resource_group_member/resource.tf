resource "huggingface_resource_group" "research" {
  organization = "my-org"
  name         = "research"
}

# A member of the organization, with the role it has in the organization.
resource "huggingface_resource_group_member" "alice" {
  organization      = huggingface_resource_group.research.organization
  resource_group_id = huggingface_resource_group.research.group_id
  username          = "alice"
  role              = "inherit"
}

# Another one, who only reads the repositories of the group.
resource "huggingface_resource_group_member" "bob" {
  organization      = huggingface_resource_group.research.organization
  resource_group_id = huggingface_resource_group.research.group_id
  username          = "bob"
  role              = "read"
}
