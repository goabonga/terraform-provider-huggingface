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

variable "max_replicas" {
  type = number
}

variable "scale_to_zero_timeout_minutes" {
  type    = number
  default = null
}

# A tiny public model on the smallest CPU, which scales to zero: the
# endpoint is billed for the few minutes the test keeps it.
resource "huggingface_inference_endpoint" "endpoint" {
  name                          = var.name
  repository                    = "hf-internal-testing/tiny-random-BertForSequenceClassification"
  framework                     = "pytorch"
  task                          = "text-classification"
  vendor                        = "aws"
  region                        = "us-east-1"
  accelerator                   = "cpu"
  instance_type                 = "intel-spr"
  instance_size                 = "x1"
  min_replicas                  = 0
  max_replicas                  = var.max_replicas
  scale_to_zero_timeout_minutes = var.scale_to_zero_timeout_minutes
  wait_timeout_seconds          = 900
}

output "id" {
  value = huggingface_inference_endpoint.endpoint.id
}

# The status itself changes with the calls the endpoint receives.
output "settled" {
  value = contains(["running", "scaledToZero"], huggingface_inference_endpoint.endpoint.status)
}

output "has_url" {
  value = startswith(huggingface_inference_endpoint.endpoint.url, "https://")
}

output "replicas" {
  value = join(" ", [
    huggingface_inference_endpoint.endpoint.min_replicas,
    huggingface_inference_endpoint.endpoint.max_replicas,
  ])
}

output "scale_to_zero_timeout_minutes" {
  value = huggingface_inference_endpoint.endpoint.scale_to_zero_timeout_minutes
}
