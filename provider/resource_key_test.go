package provider

import (
	"context"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResourceKeyLifecycle(t *testing.T) {
	api := newFakeAPI(t)
	api.resp["/key/generate"] = `{"key":"sk-custom-0123456789","token":"hash-1"}`
	api.resp["/key/info"] = `{"key":"hash-1","info":{"key_alias":"ci","team_id":"team-1","models":["gpt-4o"],"max_budget":2.5}}`
	api.resp["/key/update"] = `{}`
	api.resp["/key/delete"] = `{}`

	res := resourceKey()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"key_alias": "ci",
		"key":       "sk-custom-0123456789",
		"team_id":   "team-1",
		"models":    []interface{}{"gpt-4o"},
		"duration":  "90d",
	})

	require.False(t, res.CreateContext(context.Background(), d, api.client()).HasError())
	gen := api.bodies["/key/generate"]
	assert.Equal(t, "sk-custom-0123456789", gen["key"])
	assert.Equal(t, "ci", gen["key_alias"])
	assert.Equal(t, "team-1", gen["team_id"])
	assert.Equal(t, "90d", gen["duration"])
	assert.Equal(t, "hash-1", d.Id())
	assert.Equal(t, "sk-custom-0123456789", d.Get("key"))

	require.False(t, res.ReadContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, 2.5, d.Get("max_budget"))

	require.NoError(t, d.Set("models", []interface{}{"gpt-4o", "claude"}))
	require.False(t, res.UpdateContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, "sk-custom-0123456789", api.bodies["/key/update"]["key"])
	assert.Equal(t, []interface{}{"gpt-4o", "claude"}, api.bodies["/key/update"]["models"])

	require.False(t, res.DeleteContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, []interface{}{"sk-custom-0123456789"}, api.bodies["/key/delete"]["keys"])
}

func TestResourceKeyGeneratedKeyStored(t *testing.T) {
	api := newFakeAPI(t)
	api.resp["/key/generate"] = `{"key":"sk-generated-by-litellm","token":"hash-2"}`
	api.resp["/key/info"] = `{"info":{"key_alias":"ci"}}`

	res := resourceKey()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"key_alias": "ci"})

	require.False(t, res.CreateContext(context.Background(), d, api.client()).HasError())
	_, sent := api.bodies["/key/generate"]["key"]
	assert.False(t, sent, "no key configured: LiteLLM must generate it")
	assert.Equal(t, "sk-generated-by-litellm", d.Get("key"))
}

func TestResourceKeyReadGone(t *testing.T) {
	api := newFakeAPI(t)
	api.status["/key/info"] = http.StatusNotFound

	res := resourceKey()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"key_alias": "ci"})
	d.SetId("hash-1")

	assert.False(t, res.ReadContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, "", d.Id())
}

func TestResourceKeyRejectsBadPrefix(t *testing.T) {
	validate := resourceKey().Schema["key"].ValidateDiagFunc
	require.NotNil(t, validate)
	assert.False(t, validate("sk-abc", nil).HasError())
	assert.True(t, validate("abc", nil).HasError())
}
