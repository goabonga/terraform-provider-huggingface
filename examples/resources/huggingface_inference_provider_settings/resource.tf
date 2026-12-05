# At most 10 dollars a month for the inference providers, beyond the
# included credits. The Hub only lets the limit be written: removing the
# resource leaves it as it is.
resource "huggingface_inference_provider_settings" "this" {
  spending_limit_cents = 1000
}
