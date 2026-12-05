# The commit the default branch of a model is at.
data "huggingface_repo_branch" "main" {
  repo_id = "openai-community/gpt2"
  name    = "main"
}

output "gpt2_commit" {
  value = data.huggingface_repo_branch.main.target_commit
}
