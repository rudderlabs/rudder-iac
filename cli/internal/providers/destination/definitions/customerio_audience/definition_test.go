package customerioaudience_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	customerioaudience "github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/customerio_audience"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/testutil"
)

func TestNewDefinitionMetadata(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerioaudience.NewDefinition()))

	registered, err := registry.Get("customerio_audience", 1)
	require.NoError(t, err)

	assert.Equal(t, "customerio_audience", registered.Type)
	assert.Equal(t, "CUSTOMERIO_AUDIENCE", registered.APIType)
	assert.Equal(t, int64(1), registered.Version)
	assert.Equal(t, []string{"app_api_key", "api_key", "site_id"}, registered.SecretKeys())

	expectedSourceTypes := []string{"warehouse"}
	assert.Equal(t, expectedSourceTypes, registered.SupportedSourceTypes())

	for _, sourceType := range expectedSourceTypes {
		modes, err := registered.ConnectionModes(sourceType)
		require.NoError(t, err)
		assert.Equal(t, []string{"cloud"}, modes)
	}

	assert.NotContains(t, registered.SupportedSourceTypes(), "android")
	assert.NotContains(t, registered.SupportedSourceTypes(), "web")
	assert.NotContains(t, registered.SupportedSourceTypes(), "cloud")

	assert.Equal(t, []string{"mirror"}, registered.SyncBehaviours())
	assert.False(t, registered.SupportsVisualMapper())

	byAPI, err := registry.GetByAPIType("CUSTOMERIO_AUDIENCE", 1)
	require.NoError(t, err)
	assert.Equal(t, registered, byAPI)
}

func TestCustomerioAudienceConfigValidation(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerioaudience.NewDefinition()))
	registered, err := registry.Get("customerio_audience", 1)
	require.NoError(t, err)

	t.Run("missing site_id", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"api_key":     "api-key-1",
			"app_api_key": "app-api-key-1",
			"region":      "US",
		})
		require.NotEmpty(t, errors)
		assert.Equal(t, "/site_id", errors[0].Path)
		assert.Contains(t, errors[0].Message, "required")
	})

	t.Run("missing api_key", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"site_id":     "site-id-1",
			"app_api_key": "app-api-key-1",
			"region":      "US",
		})
		require.NotEmpty(t, errors)
		assert.Equal(t, "/api_key", errors[0].Path)
		assert.Contains(t, errors[0].Message, "required")
	})

	t.Run("missing app_api_key", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"site_id": "site-id-1",
			"api_key": "api-key-1",
			"region":  "US",
		})
		require.NotEmpty(t, errors)
		assert.Equal(t, "/app_api_key", errors[0].Path)
		assert.Contains(t, errors[0].Message, "required")
	})

	t.Run("missing region", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"site_id":     "site-id-1",
			"api_key":     "api-key-1",
			"app_api_key": "app-api-key-1",
		})
		require.NotEmpty(t, errors)
		assert.Equal(t, "/region", errors[0].Path)
		assert.Contains(t, errors[0].Message, "required")
	})

	t.Run("invalid region", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"site_id":     "site-id-1",
			"api_key":     "api-key-1",
			"app_api_key": "app-api-key-1",
			"region":      "APAC",
		})
		require.NotEmpty(t, errors)
		assert.Equal(t, "/region", errors[0].Path)
		assert.Contains(t, errors[0].Message, "must be one of")
	})

	// schema.json declares a plain enum with no {{ … || … }} branch, so a
	// templated value would be stored verbatim and rejected by the backend.
	t.Run("region rejects dynamic values", func(t *testing.T) {
		t.Parallel()
		for _, value := range []string{
			"{{ .CUSTOMERIO_REGION }}",
			`{{ .CUSTOMERIO_REGION || US }}`,
			"env.CUSTOMERIO_REGION",
		} {
			errors := registered.ValidateConfig(map[string]any{
				"site_id":     "site-id-1",
				"api_key":     "api-key-1",
				"app_api_key": "app-api-key-1",
				"region":      value,
			})
			require.NotEmpty(t, errors, value)
			assert.Equal(t, "/region", errors[0].Path)
		}
	})

	t.Run("credentials reject overlong values and line breaks", func(t *testing.T) {
		t.Parallel()

		for _, field := range []string{"site_id", "api_key", "app_api_key"} {
			t.Run(field, func(t *testing.T) {
				t.Parallel()
				config := map[string]any{
					"site_id":     "site-id-1",
					"api_key":     "api-key-1",
					"app_api_key": "app-api-key-1",
					"region":      "US",
				}
				for _, value := range []string{strings.Repeat("a", 101), "bad\nvalue"} {
					config[field] = value

					errors := registered.ValidateConfig(config)
					require.Len(t, errors, 1, value)
					assert.Equal(t, "/"+field, errors[0].Path)
				}
			})
		}
	})

	// connection_mode is definition-level metadata (ConnectionModes), never a
	// user-settable config key — the same treatment every other definition gives it.
	// connection_mode legality is per source type, taken from this definition's
	// own ConnectionModes map rather than a shared enum.
	t.Run("connection_mode accepts a supported mode", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"connection_mode": map[string]any{"warehouse": "cloud"},
		})

		for _, err := range errors {
			assert.NotEqual(t, "/connection_mode/warehouse", err.Path)
		}
	})

	t.Run("connection_mode rejects an unsupported mode", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"connection_mode": map[string]any{"warehouse": "device"},
		})

		var found bool
		for _, err := range errors {
			if err.Path == "/connection_mode/warehouse" {
				found = true
				assert.Contains(t, err.Message, "must be one of")
			}
		}
		assert.True(t, found, "expected /connection_mode/warehouse to be rejected")
	})

	t.Run("valid minimal config", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"site_id":     "site-id-1",
			"api_key":     "api-key-1",
			"app_api_key": "app-api-key-1",
			"region":      "US",
		})
		assert.Empty(t, errors)
	})

	t.Run("valid full config", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"site_id":     "site-id-1",
			"api_key":     "api-key-1",
			"app_api_key": "app-api-key-1",
			"region":      "EU",
			"consent_management": map[string]any{
				"warehouse": []any{
					map[string]any{
						"provider":            "custom",
						"resolution_strategy": "and",
						"consents":            []any{"one_warehouse", "two_warehouse"},
					},
				},
			},
		})
		assert.Empty(t, errors)
	})

	t.Run("valid example yaml config", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"site_id":     "abc123site",
			"api_key":     "track-api-key-secret",
			"app_api_key": "app-api-key-secret",
			"region":      "US",
			"consent_management": map[string]any{
				"warehouse": []any{
					map[string]any{
						"provider": "oneTrust",
						"consents": []any{"analytics"},
					},
				},
			},
		})
		assert.Empty(t, errors)
	})

	t.Run("unknown key rejected", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"site_id":     "site-id-1",
			"api_key":     "api-key-1",
			"app_api_key": "app-api-key-1",
			"region":      "US",
			"not_a_field": true,
		})
		require.NotEmpty(t, errors)
		assert.Equal(t, "/not_a_field", errors[0].Path)
		assert.Contains(t, errors[0].Message, "unknown config field")
	})

	t.Run("unsupported consent source rejected", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(map[string]any{
			"site_id":     "site-id-1",
			"api_key":     "api-key-1",
			"app_api_key": "app-api-key-1",
			"region":      "US",
			"consent_management": map[string]any{
				"web": []any{},
			},
		})

		require.Len(t, errors, 1)
		assert.Equal(t, "/consent_management/web", errors[0].Path)
		assert.Contains(t, errors[0].Message, "source type 'web' is not supported")
	})

	t.Run("invalid consent provider rejected", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(map[string]any{
			"site_id":     "site-id-1",
			"api_key":     "api-key-1",
			"app_api_key": "app-api-key-1",
			"region":      "US",
			"consent_management": map[string]any{
				"warehouse": []any{
					map[string]any{"provider": "unknown"},
				},
			},
		})

		require.Len(t, errors, 1)
		assert.Equal(t, "/consent_management/warehouse/0/provider", errors[0].Path)
		assert.Contains(t, errors[0].Message, "'provider' must be one of")
	})
}

func TestCustomerioAudienceConversionRoundTrip(t *testing.T) {
	t.Parallel()

	def := customerioaudience.NewDefinition()
	testutil.AssertConversion(t, def.Properties, []testutil.ConversionCase{
		{
			Name: "minimal",
			LocalJSON: `{
				"site_id": "site-id-1",
				"api_key": "api-key-1",
				"app_api_key": "app-api-key-1",
				"region": "US"
			}`,
			APIJSON: `{
				"siteId": "site-id-1",
				"apiKey": "api-key-1",
				"appApiKey": "app-api-key-1",
				"region": "US"
			}`,
		},
		{
			Name: "full with consent",
			LocalJSON: `{
				"site_id": "site-id-1",
				"api_key": "api-key-1",
				"app_api_key": "app-api-key-1",
				"region": "EU",
				"consent_management": {
					"warehouse": [
						{
							"provider": "custom",
							"resolution_strategy": "and",
							"consents": ["one_warehouse", "two_warehouse", "three_warehouse"]
						}
					]
				}
			}`,
			APIJSON: `{
				"siteId": "site-id-1",
				"apiKey": "api-key-1",
				"appApiKey": "app-api-key-1",
				"region": "EU",
				"consentManagement": {
					"warehouse": [
						{
							"provider": "custom",
							"resolutionStrategy": "and",
							"consents": [
								{"consent": "one_warehouse"},
								{"consent": "two_warehouse"},
								{"consent": "three_warehouse"}
							]
						}
					]
				}
			}`,
		},
	})
}

// A DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY account supplies all four
// credential fields at delivery, so a linked config needs none of them. The
// config model accepts each beside the link; the destination rule refuses the
// ones the accounts registry calls secret.
func TestCustomerioAudienceLinkedAccount(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerioaudience.NewDefinition()))
	registered, err := registry.Get("customerio_audience", 1)
	require.NoError(t, err)

	linked := func() map[string]any {
		return map[string]any{"rudder_account_id": "#account:cio-audience"}
	}

	assert.Empty(t, registered.ValidateConfig(linked()))
	assert.Equal(t, []string{"site_id", "api_key", "app_api_key", "region"}, registered.AccountSuppliedKeys(linked()))
	assert.Nil(t, registered.AccountSuppliedKeys(map[string]any{"rudder_account_id": ""}))

	for key, value := range map[string]any{
		"site_id": "site-id-1", "api_key": "api-key-1", "app_api_key": "app-api-key-1", "region": "US",
	} {
		t.Run("accepts "+key+" beside the account", func(t *testing.T) {
			t.Parallel()

			config := linked()
			config[key] = value

			assert.Empty(t, registered.ValidateConfig(config))
		})
	}

	t.Run("round trips rudderAccountId", func(t *testing.T) {
		t.Parallel()

		local := map[string]any{"rudder_account_id": "acc-1"}
		api, err := registered.LocalToAPI(local)
		require.NoError(t, err)
		assert.Equal(t, map[string]any{"rudderAccountId": "acc-1"}, api)

		back, err := registered.APIToLocal(api)
		require.NoError(t, err)
		assert.Equal(t, local, back)
	})
}
