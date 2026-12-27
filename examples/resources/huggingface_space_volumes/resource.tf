resource "huggingface_repo" "space" {
  type = "space"
  name = "my-space"
  sdk  = "docker"
}

resource "huggingface_bucket" "data" {
  name    = "my-space-data"
  private = true
}

# What the Space mounts: a bucket it writes to and a model it reads.
resource "huggingface_space_volumes" "space" {
  repo_id = huggingface_repo.space.repo_id
  volumes = [
    {
      type       = "bucket"
      source     = huggingface_bucket.data.id
      mount_path = "/data"
    },
    {
      type       = "model"
      source     = "openai-community/gpt2"
      mount_path = "/models/gpt2"
      revision   = "main"
      path       = "onnx"
    },
  ]
}
