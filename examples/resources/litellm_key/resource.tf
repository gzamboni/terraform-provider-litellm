resource "litellm_key" "ci" {
  key_alias = "ci"
  # Optional: choose the token (must start with sk-). Leave it out to let LiteLLM generate one.
  key      = "sk-replace-with-a-long-random-value"
  team_id  = litellm_team.ops.id
  models   = ["gpt-4o"]
  duration = "90d"
}
