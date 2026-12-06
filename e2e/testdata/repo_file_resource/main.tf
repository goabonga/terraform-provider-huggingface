terraform {
  required_providers {
    huggingface = {
      source = "goabonga/huggingface"
    }
  }
}

# The token comes from the HF_TOKEN environment variable.
provider "huggingface" {}

variable "name" {
  type = string
}

resource "huggingface_repo" "model" {
  name    = var.name
  private = true
}

variable "content" {
  type = string
}

variable "commit_message" {
  type    = string
  default = null
}

resource "huggingface_repo_file" "notes" {
  repo_id        = huggingface_repo.model.repo_id
  path           = "docs/notes.md"
  content        = var.content
  commit_message = var.commit_message
}

# Other files of the same repository: the CLI creates them at the same
# time, and the Hub only takes the commits of a repository one at a time.
resource "huggingface_repo_file" "pages" {
  for_each = toset(["one", "two", "three", "four"])

  repo_id = huggingface_repo.model.repo_id
  path    = "docs/${each.key}.md"
  content = "# Page ${each.key}\n"
}

# The commit of the default branch after the files.
data "huggingface_repo_branch" "main" {
  repo_id    = huggingface_repo.model.repo_id
  name       = "main"
  depends_on = [huggingface_repo_file.notes, huggingface_repo_file.pages]
}

output "id" {
  value = huggingface_repo_file.notes.id
}

output "blob_id" {
  value = huggingface_repo_file.notes.blob_id
}

output "commit" {
  value = data.huggingface_repo_branch.main.target_commit
}
