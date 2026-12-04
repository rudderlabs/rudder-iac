package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/rudderlabs/rudder-iac/cli/internal/config"
)

func TestNormalizeExpiry(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "2027-01-02T03:04:05Z", normalizeExpiry("2027-01-02T03:04:05.000Z"))
	assert.Equal(t, "2027-01-02T01:04:05Z", normalizeExpiry("2027-01-02T03:04:05+02:00"))
	assert.Empty(t, normalizeExpiry(""))
	assert.Empty(t, normalizeExpiry("tomorrow"))
}

func TestExpiryClause(t *testing.T) {
	t.Parallel()

	assert.Equal(t, " and expires on 2 Jan 2027", expiryClause("2027-01-02T03:04:05Z"))
	assert.Empty(t, expiryClause(""))
}

func TestExpiryWarning(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	login := func(expiresAt string) config.Config {
		var cfg config.Config
		cfg.Auth.TokenStore = config.TokenStoreKeychain
		cfg.Auth.TokenExpiresAt = expiresAt
		return cfg
	}
	file := login("2026-12-01T00:00:00Z")
	file.Auth.TokenStore = ""

	tests := []struct {
		name     string
		cfg      config.Config
		envToken bool
		want     string
	}{
		{name: "far from expiry", cfg: login("2027-01-02T00:00:00Z")},
		{name: "a week away", cfg: login("2026-12-10T12:00:00Z"), want: "The stored access token expires on 10 Dec 2026. Run `rudder-cli auth login` to renew it."},
		{name: "already expired", cfg: login("2026-12-01T00:00:00Z"), want: "The stored access token expired on 1 Dec 2026. Run `rudder-cli auth login` to sign in again."},
		{name: "no expiry recorded", cfg: login("")},
		{name: "an unreadable expiry", cfg: login("soon")},
		{name: "a token from the environment wins", cfg: login("2026-12-01T00:00:00Z"), envToken: true},
		{name: "not a browser login", cfg: file},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, ExpiryWarning(tt.cfg, now, tt.envToken))
		})
	}
}
