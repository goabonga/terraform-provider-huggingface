resource "huggingface_repo" "model" {
  name = "my-model"
}

# A release of the default branch, as it is when the tag is created.
resource "huggingface_repo_tag" "release" {
  repo_id = huggingface_repo.model.repo_id
  name    = "v1.0"
  message = "First release"
}

# A name for a commit of a dataset.
resource "huggingface_repo_tag" "snapshot" {
  repo_type = "dataset"
  repo_id   = "my-org/my-dataset"
  name      = "2026-12"
  revision  = "154ecd9feaf253f9202042f1c79a591f5e3ec0e0"
}
