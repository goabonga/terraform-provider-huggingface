resource "huggingface_repo" "model" {
  name = "my-model"
}

# A branch for the experiments, from the default branch.
resource "huggingface_repo_branch" "experiments" {
  repo_id = huggingface_repo.model.repo_id
  name    = "experiments"
}

# A branch of a dataset, from one of its tags.
resource "huggingface_repo_branch" "fixes" {
  repo_type      = "dataset"
  repo_id        = "my-org/my-dataset"
  name           = "fixes/v1"
  starting_point = "v1.0"
}
