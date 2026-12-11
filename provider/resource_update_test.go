package provider

import (
	"context"
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// dataWithDiff builds the ResourceData Terraform hands to Update: prior state plus the planned change.
func dataWithDiff(t *testing.T, res *schema.Resource, id string, old map[string]string, cfg map[string]interface{}) *schema.ResourceData {
	t.Helper()
	state := &terraform.InstanceState{ID: id, Attributes: old}
	diff, err := schema.InternalMap(res.Schema).Diff(context.Background(), state, terraform.NewResourceConfigRaw(cfg), nil, nil, true)
	require.NoError(t, err)
	d, err := schema.InternalMap(res.Schema).Data(state, diff)
	require.NoError(t, err)
	return d
}

// Removing an optional limit from the configuration must clear it in LiteLLM: null for numbers and strings, an
// empty list for models (0 would mean a zero budget, not "unlimited").
func TestResourceTeamUpdateClearsRemovedFields(t *testing.T) {
	api := newFakeAPI(t)
	api.resp["/team/update"] = `{}`
	api.resp["/team/info"] = `{"team_info":{"team_alias":"ops"}}`

	res := resourceTeam()
	d := dataWithDiff(t, res, "team-1",
		map[string]string{"id": "team-1", "team_alias": "ops", "max_budget": "50", "tpm_limit": "100", "budget_duration": "30d", "models.#": "1", "models.0": "gpt"},
		map[string]interface{}{"team_alias": "ops"})

	require.False(t, res.UpdateContext(context.Background(), d, api.client()).HasError())
	body := api.bodies["/team/update"]
	for _, k := range []string{"max_budget", "tpm_limit", "budget_duration"} {
		v, present := body[k]
		assert.True(t, present, "%s must be sent so LiteLLM clears it", k)
		assert.Nil(t, v, "%s is cleared with null", k)
	}
	assert.Equal(t, []interface{}{}, body["models"], "an emptied model list is sent as [] (all models)")
}

// LiteLLM's /user/update ignores teams: membership goes through /team/member_add and /team/member_delete.
func TestResourceUserUpdateMovesTeamMembership(t *testing.T) {
	api := newFakeAPI(t)
	api.resp["/user/update"] = `{}`
	api.resp["/user/info"] = `{"user_info":{"user_role":"internal_user","teams":["b","c"]}}`
	api.resp["/team/member_add"] = `{}`
	api.resp["/team/member_delete"] = `{}`

	res := resourceUser()
	d := dataWithDiff(t, res, "alice",
		map[string]string{"id": "alice", "user_id": "alice", "user_role": "internal_user", "teams.#": "2",
			fmt.Sprintf("teams.%d", schema.HashString("a")): "a", fmt.Sprintf("teams.%d", schema.HashString("b")): "b"},
		map[string]interface{}{"user_id": "alice", "teams": []interface{}{"b", "c"}})

	require.False(t, res.UpdateContext(context.Background(), d, api.client()).HasError())
	assert.NotContains(t, api.bodies["/user/update"], "teams", "/user/update ignores teams")
	assert.Equal(t, map[string]interface{}{"team_id": "a", "user_id": "alice"}, api.bodies["/team/member_delete"])
	assert.Equal(t, map[string]interface{}{"team_id": "c", "member": map[string]interface{}{"user_id": "alice", "role": "user"}}, api.bodies["/team/member_add"])
}
