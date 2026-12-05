data "huggingface_repo_trusted_publisher" "release" {
  repo_id      = "my-org/my-model"
  publisher_id = "6b14217c5951b1600694e310"
}

output "release_issuer" {
  value = data.huggingface_repo_trusted_publisher.release.issuer_url
}
