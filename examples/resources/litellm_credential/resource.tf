resource "litellm_credential" "openrouter" {
  credential_name   = "openrouter"
  credential_values = { api_key = var.openrouter_api_key }
}

# Models refer to it by name instead of carrying their own api_key.
resource "litellm_model" "embed" {
  model_name     = "embed"
  litellm_params = { model = "openrouter/nvidia/nemotron-3.5-embed-1b:free", litellm_credential_name = litellm_credential.openrouter.credential_name }
  model_info     = { id = "embed", mode = "embedding" }
}
