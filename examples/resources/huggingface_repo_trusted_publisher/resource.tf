resource "huggingface_repo" "model" {
  name = "my-model"
}

# The release workflow of a GitHub repository uploads the model without a
# token stored in its secrets: only the workflows of its version tags.
resource "huggingface_repo_trusted_publisher" "release" {
  repo_id    = huggingface_repo.model.repo_id
  issuer_url = "https://token.actions.githubusercontent.com"
  claims = {
    repository = { value = "my-org/my-model" }
    ref        = { kind = "prefix", value = "refs/tags/v" }
  }
}

# The tests of the pull requests only read a private dataset.
resource "huggingface_repo_trusted_publisher" "tests" {
  repo_type  = "dataset"
  repo_id    = "my-org/my-dataset"
  issuer_url = "https://token.actions.githubusercontent.com"
  claims = {
    repository = { value = "my-org/my-model" }
  }
  permissions = ["repo.content.read"]
}
