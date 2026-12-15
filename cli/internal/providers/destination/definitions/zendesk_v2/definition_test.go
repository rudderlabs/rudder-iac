package zendeskv2_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/testutil"
	zendeskv2 "github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/zendesk_v2"
)

func registeredZendesk(t *testing.T) *definitions.RegisteredDefinition {
	t.Helper()
	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(zendeskv2.NewDefinition()))
	registered, err := registry.Get("zendesk", 2)
	require.NoError(t, err)
	return registered
}

func TestNewDefinitionMetadata(t *testing.T) {
	t.Parallel()
	registered := registeredZendesk(t)

	assert.Equal(t, "zendesk", registered.Type)
	assert.Equal(t, "Zendesk", registered.DisplayName)
	assert.Equal(t, "ZENDESK", registered.APIType)
	assert.Equal(t, int64(2), registered.Version)
	assert.Empty(t, registered.SecretKeys())
	assert.Equal(t, []string{
		"android", "android_kotlin", "ios", "ios_swift", "web", "unity",
		"react_native", "flutter", "cordova", "cloud", "warehouse",
	}, registered.SupportedSourceTypes())
	for _, sourceType := range registered.SupportedSourceTypes() {
		modes, err := registered.ConnectionModes(sourceType)
		require.NoError(t, err)
		assert.Equal(t, []string{"cloud"}, modes)
	}
	assert.Nil(t, zendeskv2.NewDefinition().SyncBehaviours)
	assert.Equal(t, []string{"upsert", "mirror", "full"}, registered.SyncBehaviours())
	assert.False(t, registered.SupportsVisualMapper())
}

func TestZendeskV2ConfigValidation(t *testing.T) {
	t.Parallel()
	registered := registeredZendesk(t)

	cases := []struct {
		name       string
		config     map[string]any
		wantPath   string
		wantPhrase string
	}{
		{"missing account", map[string]any{}, "/rudder_account_id", "required"},
		{"empty account", map[string]any{"rudder_account_id": ""}, "/rudder_account_id", "required"},
		{"account longer than 100", map[string]any{"rudder_account_id": strings.Repeat("a", 101)}, "/rudder_account_id", "must be at most 100 characters"},
		{"multiline account", map[string]any{"rudder_account_id": "abc\ndef"}, "/rudder_account_id", "must be at most 100 characters"},
		{"template cannot evade account length", map[string]any{"rudder_account_id": "{{ config.account || " + strings.Repeat("a", 110) + " }}"}, "/rudder_account_id", "must be at most 100 characters"},
		{"valid literal account", map[string]any{"rudder_account_id": "oauth-zendesk-account"}, "", ""},
		{"valid example", map[string]any{
			"rudder_account_id":     "oauth-zendesk-account",
			"source_name":           "Acme Web",
			"search_by_external_id": true,
			"connection_mode":       map[string]any{"web": "cloud", "cloud": "cloud"},
			"consent_management":    map[string]any{"web": []any{map[string]any{"provider": "oneTrust", "consents": []any{"analytics"}}}},
		}, "", ""},
		{"source name template", map[string]any{"rudder_account_id": "account", "source_name": "{{ config.name || " + strings.Repeat("x", 150) + " }}"}, "", ""},
		{"source name newline", map[string]any{"rudder_account_id": "account", "source_name": "a\nb"}, "/source_name", "must be at most 100 characters"},
		{"legacy email", map[string]any{"rudder_account_id": "account", "email": "admin@example.com"}, "/email", "unknown config field"},
		{"legacy token", map[string]any{"rudder_account_id": "account", "api_token": "token"}, "/api_token", "unknown config field"},
		{"legacy domain", map[string]any{"rudder_account_id": "account", "domain": "acme"}, "/domain", "unknown config field"},
		{"unknown key", map[string]any{"rudder_account_id": "account", "bogus": true}, "/bogus", "unknown config field"},
		{"unsupported consent source", map[string]any{"rudder_account_id": "account", "consent_management": map[string]any{"shopify": []any{}}}, "/consent_management/shopify", "not supported"},
		{"invalid consent provider", map[string]any{"rudder_account_id": "account", "consent_management": map[string]any{"ios_swift": []any{map[string]any{"provider": "invalid"}}}}, "/consent_management/ios_swift/0/provider", "must be one of"},
		{"unsupported mode", map[string]any{"rudder_account_id": "account", "connection_mode": map[string]any{"web": "device"}}, "/connection_mode/web", "must be one of"},
		{"warehouse cloud mode", map[string]any{"rudder_account_id": "account", "connection_mode": map[string]any{"warehouse": "cloud"}}, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			errors := registered.ValidateConfig(tc.config)
			if tc.wantPath == "" {
				assert.Empty(t, errors)
				return
			}
			require.Len(t, errors, 1)
			assert.Equal(t, tc.wantPath, errors[0].Path)
			assert.Contains(t, errors[0].Message, tc.wantPhrase)
		})
	}
}

func TestZendeskV2DefaultsAndConversion(t *testing.T) {
	t.Parallel()
	registered := registeredZendesk(t)
	assert.Equal(t, map[string]any{
		"rudder_account_id":                "oauth-zendesk-account",
		"create_users_as_verified":         false,
		"send_group_calls_without_user_id": false,
		"remove_users_from_organization":   false,
		"search_by_external_id":            false,
	}, registered.ApplyDefaults(map[string]any{"rudder_account_id": "oauth-zendesk-account"}))
	assert.Equal(t, true, registered.ApplyDefaults(map[string]any{
		"rudder_account_id": "oauth-zendesk-account", "search_by_external_id": true,
	})["search_by_external_id"])

	testutil.AssertConversion(t, zendeskv2.NewDefinition().Properties, []testutil.ConversionCase{
		{
			Name:      "account and optional source",
			LocalJSON: `{"rudder_account_id":"oauth-zendesk-account","source_name":"Acme Web"}`,
			APIJSON:   `{"rudderAccountId":"oauth-zendesk-account","sourceName":"Acme Web"}`,
		},
		{
			Name:      "all settings and source-scoped keys",
			LocalJSON: `{"rudder_account_id":"account","create_users_as_verified":true,"send_group_calls_without_user_id":false,"remove_users_from_organization":true,"search_by_external_id":false,"connection_mode":{"android_kotlin":"cloud","warehouse":"cloud"},"consent_management":{"ios_swift":[{"provider":"oneTrust","consents":["analytics"]}]}}`,
			APIJSON:   `{"rudderAccountId":"account","createUsersAsVerified":true,"sendGroupCallsWithoutUserId":false,"removeUsersFromOrganization":true,"searchByExternalId":false,"connectionMode":{"androidKotlin":"cloud","warehouse":"cloud"},"consentManagement":{"iosSwift":[{"provider":"oneTrust","consents":[{"consent":"analytics"}]}]}}`,
		},
	})
}
