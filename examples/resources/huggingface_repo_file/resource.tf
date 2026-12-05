resource "huggingface_repo" "space" {
  type = "space"
  name = "my-space"
  sdk  = "gradio"
}

# The application of the Space: every change of the file is a commit, and
# the Space builds again.
resource "huggingface_repo_file" "app" {
  repo_type      = "space"
  repo_id        = huggingface_repo.space.repo_id
  path           = "app.py"
  content        = file("${path.module}/app.py")
  commit_message = "Deploy the application"
}

# The card of a model, on another branch.
resource "huggingface_repo_file" "card" {
  repo_id = "my-org/my-model"
  branch  = "experiments"
  path    = "README.md"
  content = <<-EOT
    ---
    license: mit
    ---

    # My model
  EOT
}
