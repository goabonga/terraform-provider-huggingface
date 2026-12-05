data "huggingface_whoami" "me" {}

# The namespace of the repositories of the owner of the token.
output "namespace" {
  value = data.huggingface_whoami.me.name
}

# The organizations the token can write to.
output "writable_orgs" {
  value = [
    for org in data.huggingface_whoami.me.orgs : org.name
    if contains(["admin", "write"], org.role)
  ]
}
