terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

# The token comes from the HF_TOKEN environment variable.
provider "huggingface" {}

variable "name" {
  type = string
}

variable "granted" {
  type    = bool
  default = true
}

data "huggingface_whoami" "me" {}

resource "huggingface_repo" "data" {
  type    = "dataset"
  name    = var.name
  private = true
  gated   = "manual"
}

# The owner of the token is the only user the test knows of: the Hub lets
# them be given the access to their own repository.
resource "huggingface_repo_access_grant" "me" {
  count     = var.granted ? 1 : 0
  repo_type = huggingface_repo.data.type
  repo_id   = huggingface_repo.data.repo_id
  user      = data.huggingface_whoami.me.name
}

output "id" {
  value = var.granted ? huggingface_repo_access_grant.me[0].id : "none"
}

output "expected_id" {
  value = "dataset/${huggingface_repo.data.repo_id}/${data.huggingface_whoami.me.name}"
}
