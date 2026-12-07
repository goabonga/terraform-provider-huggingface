# A small model on the smallest CPU. Every minute a replica runs is billed:
# without a replica at least, the endpoint scales to zero when nobody
# calls it, and the next call wakes it up.
resource "huggingface_inference_endpoint" "classifier" {
  name          = "classifier"
  repository    = "distilbert/distilbert-base-uncased-finetuned-sst-2-english"
  framework     = "pytorch"
  task          = "text-classification"
  geo_region    = "us"
  accelerator   = "cpu"
  instance_type = "intel-spr"
  instance_size = "x1"
  min_replicas  = 0
  max_replicas  = 1
}

output "classifier_url" {
  value = huggingface_inference_endpoint.classifier.url
}

# A model served by Text Generation Inference on a GPU of an organization,
# at a cloud vendor, with one replica at least: it is billed all the time.
# The apply does not wait for the endpoint to run.
resource "huggingface_inference_endpoint" "chat" {
  namespace            = "my-org"
  name                 = "chat"
  type                 = "public"
  repository           = "HuggingFaceH4/zephyr-7b-beta"
  framework            = "pytorch"
  task                 = "text-generation"
  image                = "tgi"
  image_url            = "ghcr.io/huggingface/text-generation-inference:latest"
  vendor               = "aws"
  region               = "us-east-1"
  accelerator          = "gpu"
  instance_type        = "nvidia-a10g"
  instance_size        = "x1"
  min_replicas         = 1
  max_replicas         = 2
  wait_timeout_seconds = 0
}
