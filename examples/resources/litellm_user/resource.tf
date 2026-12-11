resource "litellm_user" "alice" {
  user_id    = "alice"
  user_email = "alice@example.com"
  user_role  = "internal_user"
  teams      = [litellm_team.ops.id]
}
