package provider

import (
	"context"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResourceCredentialLifecycle(t *testing.T) {
	api := newFakeAPI(t)
	api.resp["/credentials"] = `{}`
	api.resp["/credentials/by_name/openrouter"] = `{"credential_name":"openrouter","credential_info":{"team":"ops"},"credential_values":{"api_key":"sk-***"}}`
	api.resp["/credentials/openrouter"] = `{}`

	res := resourceCredential()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"credential_name":   "openrouter",
		"credential_values": map[string]interface{}{"api_key": "sk-secret"},
		"credential_info":   map[string]interface{}{"team": "ops"},
	})

	require.False(t, res.CreateContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, "openrouter", d.Id())
	assert.Equal(t, "openrouter", api.bodies["/credentials"]["credential_name"])
	assert.Equal(t, map[string]interface{}{"api_key": "sk-secret"}, api.bodies["/credentials"]["credential_values"])

	// LiteLLM redacts the values on read: state keeps the configured ones.
	require.False(t, res.ReadContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, map[string]interface{}{"api_key": "sk-secret"}, d.Get("credential_values"))
	assert.Equal(t, map[string]interface{}{"team": "ops"}, d.Get("credential_info"))

	require.NoError(t, d.Set("credential_values", map[string]interface{}{"api_key": "sk-rotated"}))
	require.False(t, res.UpdateContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, map[string]interface{}{"api_key": "sk-rotated"}, api.bodies["/credentials/openrouter"]["credential_values"])

	require.False(t, res.DeleteContext(context.Background(), d, api.client()).HasError())
}

func TestResourceCredentialReadGone(t *testing.T) {
	api := newFakeAPI(t)
	api.status["/credentials/by_name/openrouter"] = http.StatusNotFound

	res := resourceCredential()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"credential_name":   "openrouter",
		"credential_values": map[string]interface{}{"api_key": "sk-secret"},
	})
	d.SetId("openrouter")

	assert.False(t, res.ReadContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, "", d.Id())
}
