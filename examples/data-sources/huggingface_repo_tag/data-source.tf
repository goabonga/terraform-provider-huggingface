# The commit a release of a model marks.
data "huggingface_repo_tag" "release" {
  repo_id = "my-org/my-model"
  name    = "v1.0"
}

output "release_commit" {
  value = data.huggingface_repo_tag.release.target_commit
}
