resource "litellm_team" "ops" {
  team_alias      = "ops"
  models          = ["gpt-4o"]
  max_budget      = 50
  budget_duration = "30d"
}
