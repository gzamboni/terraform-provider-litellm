package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeAPI records the JSON bodies posted per path and serves canned responses.
type fakeAPI struct {
	t      *testing.T
	bodies map[string]map[string]interface{}
	resp   map[string]string
	status map[string]int
	server *httptest.Server
}

func newFakeAPI(t *testing.T) *fakeAPI {
	f := &fakeAPI{t: t, bodies: map[string]map[string]interface{}{}, resp: map[string]string{}, status: map[string]int{}}
	f.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
		if r.Method == http.MethodPost || r.Method == http.MethodPatch {
			var b map[string]interface{}
			require.NoError(t, json.NewDecoder(r.Body).Decode(&b))
			f.bodies[r.URL.Path] = b
		}
		if s, ok := f.status[r.URL.Path]; ok {
			w.WriteHeader(s)
		}
		w.Write([]byte(f.resp[r.URL.Path]))
	}))
	t.Cleanup(f.server.Close)
	return f
}

func (f *fakeAPI) client() *LitellmClient {
	return &LitellmClient{ApiToken: "test-token", ApiBaseURL: f.server.URL}
}

func TestResourceTeamLifecycle(t *testing.T) {
	api := newFakeAPI(t)
	api.resp["/team/new"] = `{"team_id":"team-1"}`
	api.resp["/team/info"] = `{"team_id":"team-1","team_info":{"team_alias":"ops","models":["gpt-4o"],"max_budget":10,"tpm_limit":1000}}`
	api.resp["/team/update"] = `{}`
	api.resp["/team/delete"] = `{}`

	res := resourceTeam()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{
		"team_alias": "ops",
		"models":     []interface{}{"gpt-4o"},
		"max_budget": 10.0,
		"tpm_limit":  1000,
	})

	require.False(t, res.CreateContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, "team-1", d.Id())
	assert.Equal(t, "ops", api.bodies["/team/new"]["team_alias"])
	assert.Equal(t, []interface{}{"gpt-4o"}, api.bodies["/team/new"]["models"])
	assert.Equal(t, 10.0, api.bodies["/team/new"]["max_budget"])

	require.False(t, res.ReadContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, "ops", d.Get("team_alias"))
	assert.Equal(t, 1000, d.Get("tpm_limit"))

	require.NoError(t, d.Set("models", []interface{}{"gpt-4o", "claude"}))
	require.False(t, res.UpdateContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, "team-1", api.bodies["/team/update"]["team_id"])
	assert.Equal(t, []interface{}{"gpt-4o", "claude"}, api.bodies["/team/update"]["models"])

	require.False(t, res.DeleteContext(context.Background(), d, api.client()).HasError())
	assert.Equal(t, []interface{}{"team-1"}, api.bodies["/team/delete"]["team_ids"])
}

func TestResourceTeamReadGone(t *testing.T) {
	api := newFakeAPI(t)
	api.status["/team/info"] = http.StatusNotFound

	res := resourceTeam()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"team_alias": "ops"})
	d.SetId("team-1")

	diags := res.ReadContext(context.Background(), d, api.client())
	assert.False(t, diags.HasError())
	assert.Equal(t, "", d.Id())
}

// LiteLLM answers 400/500 with "Team doesn't exist" for unknown ids on some versions.
func TestResourceTeamReadGoneByMessage(t *testing.T) {
	api := newFakeAPI(t)
	api.status["/team/info"] = http.StatusBadRequest
	api.resp["/team/info"] = `{"detail":{"error":"Team doesn't exist in db. Team=team-1"}}`

	res := resourceTeam()
	d := schema.TestResourceDataRaw(t, res.Schema, map[string]interface{}{"team_alias": "ops"})
	d.SetId("team-1")

	diags := res.ReadContext(context.Background(), d, api.client())
	assert.False(t, diags.HasError())
	assert.Equal(t, "", d.Id())
}
