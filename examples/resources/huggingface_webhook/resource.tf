variable "webhook_secret" {
  type      = string
  sensitive = true
}

# Called when a model changes, and for everything that happens in the
# repositories of an organization.
resource "huggingface_webhook" "ci" {
  url = "https://ci.example.com/hooks/huggingface"
  watched = [
    { type = "model", name = "my-org/my-model" },
    { type = "org", name = "my-org" },
  ]
  domains = ["repo", "discussion"]
  # Sent in the X-Webhook-Secret header; it is stored in the state.
  secret = var.webhook_secret
}
