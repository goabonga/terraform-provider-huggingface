# Only authenticated requests from the network of the company reach the
# repositories of the organization. These settings need an Enterprise plan.
resource "huggingface_organization_network_security" "this" {
  organization           = "my-org"
  enforce_auth           = true
  enforce_ip_restriction = true
  ip_ranges              = ["192.0.2.0/24", "2001:db8::/32"]
}
