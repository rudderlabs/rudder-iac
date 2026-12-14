package auth

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRevokeToken(t *testing.T) {
	t.Parallel()

	var gotMethod, gotPath, gotName, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotName, gotAuth = r.Method, r.URL.Path, r.URL.Query().Get("name"), r.Header.Get("Authorization")
	}))
	t.Cleanup(srv.Close)

	err := revokeToken(context.Background(), srv.Client(), srv.URL, "ws-1", "rudder-cli on host (2026-12-03 10:00:00 UTC)", "pat")

	require.NoError(t, err)
	assert.Equal(t, http.MethodDelete, gotMethod)
	assert.Equal(t, "/workspaces/ws-1/accessTokens", gotPath)
	assert.Equal(t, "rudder-cli on host (2026-12-03 10:00:00 UTC)", gotName)
	assert.Equal(t, "Bearer pat", gotAuth)
}

func TestRevokeBestEffort_WarnsOnFailure(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)

	var stderr bytes.Buffer
	ok := revokeBestEffort(context.Background(), srv.Client(), &stderr, srv.URL, "ws-1", "tok", "pat")

	assert.False(t, ok)
	assert.Contains(t, stderr.String(), `Could not revoke token "tok"`)
	assert.Contains(t, stderr.String(), "HTTP 403")
}

func TestRevokeBestEffort_SilentOnSuccess(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	t.Cleanup(srv.Close)

	var stderr bytes.Buffer

	assert.True(t, revokeBestEffort(context.Background(), srv.Client(), &stderr, srv.URL, "ws-1", "tok", "pat"))
	assert.Empty(t, stderr.String())
}

func TestRevokeToken_DoesNotFollowRedirects(t *testing.T) {
	t.Parallel()

	var hit bool
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit = true }))
	t.Cleanup(other.Close)
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(redirector.Close)

	err := revokeToken(context.Background(), newHTTPClient(time.Second), redirector.URL, "ws-1", "tok", "pat")

	require.Error(t, err)
	assert.False(t, hit, "the redirect target must never receive the PAT")
}
