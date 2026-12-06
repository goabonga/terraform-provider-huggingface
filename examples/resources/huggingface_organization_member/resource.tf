# The role of someone who is a member of the organization already.
# Removing the resource leaves the member with this role.
resource "huggingface_organization_member" "alice" {
  organization = "my-org"
  username     = "alice"
  role         = "write"
}
