# A secret is imported by the identifier of its Space and its key. The Hub
# does not give its value back: the next apply writes the configured one.
tofu import huggingface_space_secret.api_key my-user/my-space/API_KEY
