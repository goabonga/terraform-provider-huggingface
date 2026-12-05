resource "huggingface_repo" "space" {
  type = "space"
  name = "my-space"
  sdk  = "docker"
}

# A GPU that goes to sleep after an hour without a visit. Paid hardware is
# billed to the owner of the Space.
resource "huggingface_space_hardware" "gpu" {
  repo_id    = huggingface_repo.space.repo_id
  flavor     = "t4-small"
  sleep_time = 3600
}
