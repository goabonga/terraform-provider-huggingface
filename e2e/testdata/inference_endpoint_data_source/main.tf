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

# A tiny public model on the smallest CPU, which scales to zero. The apply
# does not wait for the endpoint: it is deleted while it starts.
resource "huggingface_inference_endpoint" "endpoint" {
  name                 = var.name
  repository           = "hf-internal-testing/tiny-random-BertForSequenceClassification"
  framework            = "pytorch"
  task                 = "text-classification"
  geo_region           = "us"
  accelerator          = "cpu"
  instance_type        = "intel-spr"
  instance_size        = "x1"
  min_replicas         = 0
  max_replicas         = 1
  wait_timeout_seconds = 0
}

data "huggingface_inference_endpoint" "endpoint" {
  namespace = huggingface_inference_endpoint.endpoint.namespace
  name      = huggingface_inference_endpoint.endpoint.name
}

output "same_id" {
  value = data.huggingface_inference_endpoint.endpoint.id == huggingface_inference_endpoint.endpoint.id
}

# Neither the status nor the address: they change while the endpoint starts.
output "endpoint" {
  value = join(" ", [
    data.huggingface_inference_endpoint.endpoint.type,
    data.huggingface_inference_endpoint.endpoint.repository,
    data.huggingface_inference_endpoint.endpoint.framework,
    data.huggingface_inference_endpoint.endpoint.task,
    data.huggingface_inference_endpoint.endpoint.image,
    data.huggingface_inference_endpoint.endpoint.image_url == null ? "no-image" : "image",
    data.huggingface_inference_endpoint.endpoint.geo_region,
    data.huggingface_inference_endpoint.endpoint.accelerator,
    data.huggingface_inference_endpoint.endpoint.instance_type,
    data.huggingface_inference_endpoint.endpoint.instance_size,
    data.huggingface_inference_endpoint.endpoint.min_replicas,
    data.huggingface_inference_endpoint.endpoint.max_replicas,
  ])
}
