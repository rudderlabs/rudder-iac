package http_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	httpdest "github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/http"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/testutil"
)

func validV2MinimalConfig() map[string]any {
	return map[string]any{
		"api_url":                 "https://example.com/webhook",
		"method":                  "POST",
		"format":                  "JSON",
		"supported_message_types": []any{"track"},
		"request_body_template":   `{"event": "{{ message.event }}"}`,
		"max_batch_size":          "50",
	}
}

func TestNewDefinitionV2Metadata(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(httpdest.NewDefinition()))
	require.NoError(t, registry.Register(httpdest.NewDefinitionV2()))

	registered, err := registry.Get("http", 2)
	require.NoError(t, err)

	assert.Equal(t, "http", registered.Type)
	assert.Equal(t, "HTTP", registered.APIType)
	assert.Equal(t, int64(2), registered.Version)

	// Credentials live in the linked account, so the only config value that can
	// hold a secret is a templated header.
	assert.Equal(t, []string{"headers.from"}, registered.SecretKeys())

	expectedSourceTypes := []string{
		"android", "android_kotlin", "ios", "ios_swift", "web",
		"unity", "react_native", "flutter", "cordova", "cloud",
	}
	assert.Equal(t, expectedSourceTypes, registered.SupportedSourceTypes())

	for _, sourceType := range expectedSourceTypes {
		modes, err := registered.ConnectionModes(sourceType)
		require.NoError(t, err)
		assert.Equal(t, []string{"cloud"}, modes)
	}

	// v2's db-config drops warehouse, which v1 declares, so an rETL connection
	// to an HTTP destination still needs definition_version 1.
	assert.NotContains(t, registered.SupportedSourceTypes(), "warehouse")
	assert.NotContains(t, registered.SupportedSourceTypes(), "amp")
	assert.NotContains(t, registered.SupportedSourceTypes(), "shopify")
	assert.Empty(t, registered.GatedKeyPaths())

	assert.Equal(t, map[string]any{"authentication_enabled": false}, registered.ConfigDefaults())

	byAPI, err := registry.GetByAPIType("HTTP", 2)
	require.NoError(t, err)
	assert.Equal(t, registered, byAPI)

	// Both versions stay reachable from one registry.
	versions, err := registry.Versions("http")
	require.NoError(t, err)
	assert.Equal(t, []int64{1, 2}, versions)
}

func TestHTTPV2ConfigValidation(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(httpdest.NewDefinitionV2()))
	registered, err := registry.Get("http", 2)
	require.NoError(t, err)

	for _, tc := range []struct {
		name string
		key  string
		path string
	}{
		{name: "missing api_url", key: "api_url", path: "/api_url"},
		{name: "missing method", key: "method", path: "/method"},
		{name: "missing format", key: "format", path: "/format"},
		{name: "missing supported_message_types", key: "supported_message_types", path: "/supported_message_types"},
		{name: "missing request_body_template", key: "request_body_template", path: "/request_body_template"},
		{name: "missing max_batch_size under JSON", key: "max_batch_size", path: "/max_batch_size"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			config := validV2MinimalConfig()
			delete(config, tc.key)

			errors := registered.ValidateConfig(config)
			require.NotEmpty(t, errors)
			assert.Equal(t, tc.path, errors[0].Path)
			assert.Contains(t, errors[0].Message, "required")
		})
	}

	t.Run("FORM needs no max_batch_size", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["format"] = "FORM"
		delete(config, "max_batch_size")

		assert.Empty(t, registered.ValidateConfig(config))
	})

	t.Run("authentication_enabled needs an account", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["authentication_enabled"] = true

		errors := registered.ValidateConfig(config)
		require.NotEmpty(t, errors)
		assert.Equal(t, "/rudder_account_id", errors[0].Path)
		assert.Contains(t, errors[0].Message, "required")
	})

	t.Run("authentication_enabled with an account is valid", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["authentication_enabled"] = true
		config["rudder_account_id"] = "acc-123"

		assert.Empty(t, registered.ValidateConfig(config))
	})

	// A top-level allOf forbids every inline credential key, and v2 models none
	// of them, so each is rejected as an unknown key rather than silently sent.
	for _, key := range []string{"auth", "username", "password", "bearer_token", "api_key_name", "api_key_value"} {
		t.Run("inline credential "+key+" rejected", func(t *testing.T) {
			t.Parallel()

			config := validV2MinimalConfig()
			config[key] = "whatever"

			assert.Equal(t, []definitions.ConfigError{
				{Path: "/" + key, Message: `unknown config field "` + key + `"`},
			}, registered.ValidateConfig(config))
		})
	}

	for _, tc := range []struct {
		name  string
		size  string
		valid bool
	}{
		{name: "lower bound", size: "1", valid: true},
		{name: "upper bound", size: "5000", valid: true},
		{name: "above upper bound", size: "5001", valid: false},
		{name: "zero", size: "0", valid: false},
		{name: "not a number", size: "fifty", valid: false},
	} {
		t.Run("max_batch_size "+tc.name, func(t *testing.T) {
			t.Parallel()

			config := validV2MinimalConfig()
			config["max_batch_size"] = tc.size

			errors := registered.ValidateConfig(config)
			if tc.valid {
				assert.Empty(t, errors)
				return
			}
			require.NotEmpty(t, errors)
			assert.Equal(t, "/max_batch_size", errors[0].Path)
		})
	}

	t.Run("unsupported message type rejected", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["supported_message_types"] = []any{"track", "video"}

		assert.Equal(t, []definitions.ConfigError{{
			Path:    "/supported_message_types/1",
			Message: "'supported_message_types[1]' must be one of [identify track page screen group alias]",
		}}, registered.ValidateConfig(config))
	})

	t.Run("empty supported_message_types rejected", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["supported_message_types"] = []any{}

		assert.Equal(t, []definitions.ConfigError{{
			Path:    "/supported_message_types",
			Message: "'supported_message_types' length must be greater than or equal to 1",
		}}, registered.ValidateConfig(config))
	})

	// Upstream declares uniqueItems, so a repeated type passed validate and came
	// back as a 400 from the API.
	t.Run("duplicate supported_message_types rejected", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["supported_message_types"] = []any{"track", "track"}

		errors := registered.ValidateConfig(config)
		require.Len(t, errors, 1)
		assert.Equal(t, "/supported_message_types", errors[0].Path)
		assert.Contains(t, errors[0].Message, "http_v2_unique")
	})

	t.Run("header needs a name", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["headers"] = []any{map[string]any{"from": "$.context.token"}}

		assert.Equal(t, []definitions.ConfigError{
			{Path: "/headers/0/to", Message: "'to' is required"},
		}, registered.ValidateConfig(config))
	})

	t.Run("header name may not start with a dollar", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["headers"] = []any{map[string]any{"to": "$Authorization", "from": "token"}}

		assert.Equal(t, []definitions.ConfigError{{
			Path:    "/headers/0/to",
			Message: "'to' is not valid: must be a token up to 100 characters and must not start with '$'",
		}}, registered.ValidateConfig(config))
	})

	t.Run("header name may hold a dollar after the first character", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["headers"] = []any{map[string]any{"to": "X-Auth$", "from": "$.context.token"}}

		assert.Empty(t, registered.ValidateConfig(config))
	})

	t.Run("event override must change something", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["event_overrides"] = []any{map[string]any{
			"name":   "checkout",
			"events": []any{"Order Completed"},
		}}

		errors := registered.ValidateConfig(config)
		require.NotEmpty(t, errors)
		assert.Equal(t, "/event_overrides", errors[0].Path)
	})

	t.Run("FORM forbids an event override batch size", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["format"] = "FORM"
		delete(config, "max_batch_size")
		config["event_overrides"] = []any{map[string]any{
			"name":           "checkout",
			"events":         []any{"Order Completed"},
			"max_batch_size": "10",
		}}

		errors := registered.ValidateConfig(config)
		require.NotEmpty(t, errors)
		assert.Equal(t, "/event_overrides", errors[0].Path)
	})

	t.Run("event override events are a set", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["event_overrides"] = []any{map[string]any{
			"name":           "checkout",
			"events":         []any{"Order Completed", "Order Completed"},
			"max_batch_size": "10",
		}}

		errors := registered.ValidateConfig(config)
		require.Len(t, errors, 1)
		assert.Equal(t, "/event_overrides/0/events", errors[0].Path)
		assert.Contains(t, errors[0].Message, "http_v2_unique")
	})

	// An override key written as "" used to reach the API, which rejects
	// requestBodyTemplate against `^[\s\S]{1,}$` and rejects maxBatchSize
	// whenever the key is present. The optional keys are pointers so that an
	// empty value is told apart from an absent one.
	t.Run("event override request_body_template may not be empty", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["event_overrides"] = []any{map[string]any{
			"name":                  "checkout",
			"events":                []any{"Order Completed"},
			"request_body_template": "",
		}}

		assert.Equal(t, []definitions.ConfigError{{
			Path:    "/event_overrides/0/request_body_template",
			Message: "'request_body_template' length must be greater than or equal to 1",
		}}, registered.ValidateConfig(config))
	})

	t.Run("event override max_batch_size may not be empty", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["event_overrides"] = []any{map[string]any{
			"name":           "checkout",
			"events":         []any{"Order Completed"},
			"max_batch_size": "",
		}}

		assert.Equal(t, []definitions.ConfigError{{
			Path:    "/event_overrides/0/max_batch_size",
			Message: "'max_batch_size' is not valid: must be a string integer from 1 to 5000",
		}}, registered.ValidateConfig(config))
	})

	t.Run("FORM forbids an event override batch size written as empty", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["format"] = "FORM"
		delete(config, "max_batch_size")
		config["event_overrides"] = []any{map[string]any{
			"name":           "checkout",
			"events":         []any{"Order Completed"},
			"max_batch_size": "",
		}}

		errors := registered.ValidateConfig(config)
		require.NotEmpty(t, errors)
		assert.Equal(t, "/event_overrides", errors[0].Path)
	})

	// An override that leaves the optional keys out still has to change
	// something, and path_params alone is enough.
	t.Run("event override with only path_params is valid", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["event_overrides"] = []any{map[string]any{
			"name":        "checkout",
			"events":      []any{"Order Completed"},
			"path_params": []any{map[string]any{"path": "$.orderId"}},
		}}

		assert.Empty(t, registered.ValidateConfig(config))
	})

	t.Run("blank event override name rejected", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["event_overrides"] = []any{map[string]any{
			"name":           "   ",
			"events":         []any{"Order Completed"},
			"max_batch_size": "10",
		}}

		assert.NotEmpty(t, registered.ValidateConfig(config))
	})

	t.Run("valid minimal config", func(t *testing.T) {
		t.Parallel()

		assert.Empty(t, registered.ValidateConfig(validV2MinimalConfig()))
	})

	// This is the config of the version 2 example spec in README.md, key for key,
	// so the example is checked rather than eyeballed.
	t.Run("valid full config", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["authentication_enabled"] = true
		config["rudder_account_id"] = "acc-123"
		config["supported_message_types"] = []any{"identify", "track", "page", "screen", "group", "alias"}
		config["query_params"] = []any{map[string]any{"to": "event name", "from": "$.event"}}
		config["headers"] = []any{map[string]any{"to": "X-Api-Key", "from": "$.context.token"}}
		config["path_params"] = []any{map[string]any{"path": "$.userId"}}
		config["event_overrides"] = []any{map[string]any{
			"name":                  "checkout",
			"events":                []any{"Order Completed", "Checkout Started"},
			"request_body_template": `{"id": "{{ message.userId }}"}`,
			"max_batch_size":        "10",
			"query_params":          []any{map[string]any{"to": "source", "from": "cli"}},
			"path_params":           []any{map[string]any{"path": "$.orderId"}},
		}}
		config["connection_mode"] = map[string]any{"cloud": "cloud"}

		assert.Empty(t, registered.ValidateConfig(config))
	})

	t.Run("unknown key rejected", func(t *testing.T) {
		t.Parallel()

		config := validV2MinimalConfig()
		config["not_a_key"] = "value"

		assert.NotEmpty(t, registered.ValidateConfig(config))
	})
}

func TestHTTPV2ConversionRoundTrip(t *testing.T) {
	t.Parallel()

	def := httpdest.NewDefinitionV2()

	testutil.AssertConversion(t, def.Properties, []testutil.ConversionCase{
		{
			Name: "minimal",
			LocalJSON: `{
				"api_url": "https://example.com/webhook",
				"method": "POST",
				"format": "JSON",
				"supported_message_types": ["track"],
				"request_body_template": "{\"event\": \"x\"}",
				"max_batch_size": "50"
			}`,
			APIJSON: `{
				"apiUrl": "https://example.com/webhook",
				"method": "POST",
				"format": "JSON",
				"supportedMessageTypes": ["track"],
				"requestBodyTemplate": "{\"event\": \"x\"}",
				"maxBatchSize": "50"
			}`,
		},
		{
			Name: "account-backed authentication",
			LocalJSON: `{
				"api_url": "https://example.com/webhook",
				"authentication_enabled": true,
				"rudder_account_id": "acc-123",
				"method": "POST",
				"format": "JSON",
				"supported_message_types": ["track"],
				"request_body_template": "{}",
				"max_batch_size": "50"
			}`,
			APIJSON: `{
				"apiUrl": "https://example.com/webhook",
				"authenticationEnabled": true,
				"rudderAccountId": "acc-123",
				"method": "POST",
				"format": "JSON",
				"supportedMessageTypes": ["track"],
				"requestBodyTemplate": "{}",
				"maxBatchSize": "50"
			}`,
		},
		{
			// The nested query_params and path_params inside an override rename
			// nothing, so the plain mapping copies each item whole.
			Name: "event overrides with nested request parts",
			LocalJSON: `{
				"api_url": "https://example.com/webhook",
				"method": "POST",
				"format": "JSON",
				"supported_message_types": ["track"],
				"request_body_template": "{}",
				"max_batch_size": "50",
				"query_params": [ { "to": "evt", "from": "$.event" } ],
				"headers": [ { "to": "X-Api-Key", "from": "$.context.token" } ],
				"path_params": [ { "path": "$.userId" } ],
				"event_overrides": [
					{
						"name": "checkout",
						"events": ["Order Completed"],
						"request_body_template": "{\"id\": 1}",
						"max_batch_size": "10",
						"query_params": [ { "to": "source", "from": "cli" } ],
						"path_params": [ { "path": "$.orderId" } ]
					}
				]
			}`,
			APIJSON: `{
				"apiUrl": "https://example.com/webhook",
				"method": "POST",
				"format": "JSON",
				"supportedMessageTypes": ["track"],
				"requestBodyTemplate": "{}",
				"maxBatchSize": "50",
				"queryParams": [ { "to": "evt", "from": "$.event" } ],
				"headers": [ { "to": "X-Api-Key", "from": "$.context.token" } ],
				"pathParams": [ { "path": "$.userId" } ],
				"eventOverrides": [
					{
						"name": "checkout",
						"events": ["Order Completed"],
						"requestBodyTemplate": "{\"id\": 1}",
						"maxBatchSize": "10",
						"queryParams": [ { "to": "source", "from": "cli" } ],
						"pathParams": [ { "path": "$.orderId" } ]
					}
				]
			}`,
		},
		{
			Name: "consent for a boundary-mapped source type",
			LocalJSON: `{
				"api_url": "https://example.com/webhook",
				"method": "POST",
				"format": "JSON",
				"supported_message_types": ["track"],
				"request_body_template": "{}",
				"max_batch_size": "50",
				"consent_management": {
					"android_kotlin": [ { "provider": "oneTrust", "consents": ["C0001"] } ]
				}
			}`,
			APIJSON: `{
				"apiUrl": "https://example.com/webhook",
				"method": "POST",
				"format": "JSON",
				"supportedMessageTypes": ["track"],
				"requestBodyTemplate": "{}",
				"maxBatchSize": "50",
				"consentManagement": {
					"androidKotlin": [ { "provider": "oneTrust", "consents": [ { "consent": "C0001" } ] } ]
				}
			}`,
		},
	})
}
