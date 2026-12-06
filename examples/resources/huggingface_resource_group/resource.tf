# Resource groups need a Team or Enterprise plan.
resource "huggingface_resource_group" "research" {
  organization = "my-org"
  name         = "research"
  description  = "Models and datasets of the research team"
}
