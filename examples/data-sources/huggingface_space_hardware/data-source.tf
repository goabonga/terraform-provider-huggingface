# The hardware of a Space managed elsewhere.
data "huggingface_space_hardware" "current" {
  repo_id = "my-org/my-space"
}

output "runs_on_gpu" {
  value = !startswith(data.huggingface_space_hardware.current.flavor, "cpu-")
}
