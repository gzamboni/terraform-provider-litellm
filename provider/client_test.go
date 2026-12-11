package provider

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestClient(url string) *LitellmClient {
	return &LitellmClient{ApiToken: "test-token", ApiBaseURL: url}
}

func TestDoJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/team/new", r.URL.Path)
		var in map[string]interface{}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&in))
		assert.Equal(t, "ops", in["team_alias"])
		w.Write([]byte(`{"team_id":"t-1"}`))
	}))
	defer server.Close()

	var out struct {
		TeamID string `json:"team_id"`
	}
	err := newTestClient(server.URL).DoJSON(context.Background(), http.MethodPost, "/team/new", map[string]string{"team_alias": "ops"}, &out)
	require.NoError(t, err)
	assert.Equal(t, "t-1", out.TeamID)
}

func TestDoJSONNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"detail":"nope"}`))
	}))
	defer server.Close()

	err := newTestClient(server.URL).DoJSON(context.Background(), http.MethodGet, "/team/info?team_id=x", nil, nil)
	assert.True(t, errors.Is(err, ErrNotFound))
}

func TestDoJSONError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"detail":"boom"}`))
	}))
	defer server.Close()

	err := newTestClient(server.URL).DoJSON(context.Background(), http.MethodGet, "/x", nil, nil)
	require.Error(t, err)
	assert.False(t, errors.Is(err, ErrNotFound))
	assert.Contains(t, err.Error(), "500")
	assert.Contains(t, err.Error(), "boom")
}
