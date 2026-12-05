# A webhook created from the settings of the account.
data "huggingface_webhook" "ci" {
  id = "6b1406578684776bc5891028"
}

output "webhook_is_active" {
  value = !data.huggingface_webhook.ci.disabled
}
