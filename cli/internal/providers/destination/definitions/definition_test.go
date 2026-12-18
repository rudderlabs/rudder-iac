package definitions

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/converter"
)

func TestNewRegisteredDefinition(t *testing.T) {
	t.Parallel()

	def := GA4TestDefinition()
	def.Properties = []converter.ConfigProperty{
		converter.Simple("apiSecret", "api_secret"),
	}

	registered, err := newRegisteredDefinition(def)
	require.NoError(t, err)

	assert.Same(t, def, registered.DestinationDefinition)
	assert.Equal(t, int64(1), registered.Version)
	assert.Equal(t, []string{"api_secret"}, registered.SecretKeys())
	assert.ElementsMatch(t, []string{"web", "android"}, registered.SupportedSourceTypes())

	modes, err := registered.ConnectionModes("web")
	require.NoError(t, err)
	assert.Equal(t, []string{"cloud", "device", "hybrid"}, modes)

	errors := registered.ValidateConfig(map[string]any{})
	require.NotEmpty(t, errors)
	assertConfigError(t, errors, "/api_secret", "'api_secret' is required")
}

func assertConfigError(t *testing.T, errors []ConfigError, path, message string) {
	t.Helper()

	for _, err := range errors {
		if err.Path != path {
			continue
		}
		assert.Equal(t, message, err.Message)
		return
	}

	t.Fatalf("expected validation error at %q with message %q, got %#v", path, message, errors)
}

func TestLocalSourceTypeKeys(t *testing.T) {
	t.Parallel()

	def := GA4TestDefinition()
	def.SourceTypes = []string{"web", "react_native", "amp"}

	registered, err := newRegisteredDefinition(def)
	require.NoError(t, err)
	assert.Equal(t, []string{"web", "react_native", "amp"}, registered.LocalSourceTypeKeys())
}

func TestLocalSourceTypeKeysEmpty(t *testing.T) {
	t.Parallel()

	registered, err := newRegisteredDefinition(WebhookTestDefinitionWithoutConnectionMode())
	require.NoError(t, err)
	assert.Nil(t, registered.LocalSourceTypeKeys())
}

func TestNewRegisteredDefinitionMissingNewConfig(t *testing.T) {
	t.Parallel()

	_, err := newRegisteredDefinition(&DestinationDefinition{
		Type:        "GA4",
		DisplayName: "Test",
		Version:     1,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "NewConfig is required")
}

func TestNewRegisteredDefinitionWithoutConnectionMode(t *testing.T) {
	t.Parallel()

	registered, err := newRegisteredDefinition(WebhookTestDefinitionWithoutConnectionMode())
	require.NoError(t, err)
	assert.Nil(t, registered.SupportedSourceTypes())
}

// Account keys a config model cannot hold, or that no rudder_account_id field
// can switch off, would leave the connect checks demanding keys forever.
func TestNewRegisteredDefinitionValidatesAccountKeys(t *testing.T) {
	t.Parallel()

	type linkedConfig struct {
		RudderAccountID string `mapstructure:"rudder_account_id"`
		APISecret       string `mapstructure:"api_secret"`
	}
	type unlinkedConfig struct {
		APISecret string `mapstructure:"api_secret"`
	}

	for _, tc := range []struct {
		name      string
		newConfig func() any
		keys      []string
		wantErr   string
	}{
		{name: "known keys", newConfig: func() any { return &linkedConfig{} }, keys: []string{"api_secret"}},
		{
			name: "unknown key", newConfig: func() any { return &linkedConfig{} }, keys: []string{"api_key"},
			wantErr: `validating account keys: account key "api_key" does not name a top-level config field`,
		},
		{
			name: "no account field", newConfig: func() any { return &unlinkedConfig{} }, keys: []string{"api_secret"},
			wantErr: `validating account keys: account keys need a "rudder_account_id" config field`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			def := WebhookTestDefinitionWithoutConnectionMode()
			def.NewConfig = tc.newConfig
			def.Properties = nil
			def.SecretKeys = nil
			def.AccountKeys = tc.keys

			_, err := newRegisteredDefinition(def)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, tc.wantErr)
		})
	}
}
