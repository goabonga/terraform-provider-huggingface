data "huggingface_mcp_settings" "mine" {}

output "mcp_spaces" {
  value = data.huggingface_mcp_settings.mine.spaces
}
