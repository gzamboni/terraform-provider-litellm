package provider

import (
	"context"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResourceUserLifecycle(t *testing.T) {
	api := newFakeAPI(t)
	api.resp["/user/new"] = `{"user_id":"alice"}`
	api.resp["/user/info"] = `{"user_id":"alice","user_info":{"user_email":"alice@example.test","user_role":"internal_user","teams":["team-1"],"max_budget":5}}`
	api.resp["/user/update"] = `{}`
	api.resp["/user/delete"] = `{}`

	res := resourceUser()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"user_id":    "alice",
		"user_email": "alice@example.test",
		"teams":      []interface{}{"team-1"},
		"max_budget": 5.0,
	})

	require.False(t, res.CreateContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, "alice", d.Id())
	create := api.bodies["/user/new"]
	assert.Equal(t, false, create["auto_create_key"], "a stray key per user must not be minted")
	assert.Equal(t, "alice", create["user_id"])
	assert.Equal(t, "internal_user", create["user_role"])
	assert.Equal(t, []interface{}{"team-1"}, create["teams"])

	require.False(t, res.ReadContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, "alice@example.test", d.Get("user_email"))

	require.NoError(t, d.Set("user_role", "proxy_admin_viewer"))
	require.False(t, res.UpdateContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, "alice", api.bodies["/user/update"]["user_id"])
	assert.Equal(t, "proxy_admin_viewer", api.bodies["/user/update"]["user_role"])

	require.False(t, res.DeleteContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, []interface{}{"alice"}, api.bodies["/user/delete"]["user_ids"])
}

func TestResourceUserReadGone(t *testing.T) {
	api := newFakeAPI(t)
	api.status["/user/info"] = http.StatusNotFound

	res := resourceUser()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"user_id": "alice"})
	d.SetId("alice")

	assert.False(t, res.ReadContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, "", d.Id())
}

func TestResourceUserRoleValidation(t *testing.T) {
	res := resourceUser()
	validate := res.Schema["user_role"].ValidateDiagFunc
	require.NotNil(t, validate)
	assert.False(t, validate("proxy_admin", nil).HasError())
	assert.True(t, validate("root", nil).HasError())
}
