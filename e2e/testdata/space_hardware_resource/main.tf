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

resource "huggingface_repo" "space" {
  type    = "space"
  name    = var.name
  sdk     = "docker"
  private = true
}


# The free hardware: the tests never ask for a paid one.
resource "huggingface_space_hardware" "free" {
  repo_id = huggingface_repo.space.repo_id
  flavor  = "cpu-basic"
}

output "id" {
  value = huggingface_space_hardware.free.id
}

output "flavor" {
  value = huggingface_space_hardware.free.flavor
}

output "sleep_time" {
  value = huggingface_space_hardware.free.sleep_time
}
