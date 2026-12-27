# The volumes of a Space managed elsewhere.
data "huggingface_space_volumes" "current" {
  repo_id = "my-org/my-space"
}

output "mounted_buckets" {
  value = [for v in data.huggingface_space_volumes.current.volumes : v.source if v.type == "bucket"]
}
