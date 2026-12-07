resource "huggingface_repo" "search" {
  type = "space"
  name = "search"
  sdk  = "gradio"
}

# The Spaces the MCP server of the Hub offers as tools to the agents of the
# owner of the token: this one, and one of somebody else.
resource "huggingface_mcp_settings" "tools" {
  spaces = [
    huggingface_repo.search.repo_id,
    "some-org/some-space",
  ]
}
