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

func registeredVersions(t *testing.T) (v1, v2 *definitions.RegisteredDefinition) {
	t.Helper()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerioaudience.NewDefinition()))
	require.NoError(t, registry.Register(customerioaudience.NewDefinitionV2()))

	versions, err := registry.Versions("customerio_audience")
	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{1, 2}, versions)

	v1, err = registry.Get("customerio_audience", 1)
	require.NoError(t, err)
	v2, err = registry.GetByAPIType("CUSTOMERIO_AUDIENCE", 2)
	require.NoError(t, err)
	return v1, v2
}

func TestDefinitionV2Metadata(t *testing.T) {
	t.Parallel()

	_, v2 := registeredVersions(t)

	assert.Equal(t, "customerio_audience", v2.Type)
	assert.Equal(t, int64(2), v2.Version)
	assert.Empty(t, v2.SecretKeys())
	assert.Equal(t, []string{"warehouse"}, v2.SupportedSourceTypes())
	assert.Equal(t, []string{"mirror"}, v2.SyncBehaviours())
}

func TestDefinitionV2Validation(t *testing.T) {
	t.Parallel()

	v1, v2 := registeredVersions(t)

	for name, value := range map[string]string{
		"reference":  "#account:cio-audience",
		"literal id": "2vQyGzlGOX8Ga9XGxTiYdfVYuNL",
		// An unresolved reference is validated as written, so a long spec id
		// must not hit a length limit.
		"reference to a long spec id": "#account:" + strings.Repeat("a", 120),
	} {
		t.Run("version 2 accepts an account "+name, func(t *testing.T) {
			t.Parallel()
			assert.Empty(t, v2.ValidateConfig(map[string]any{
				"rudder_account_id": value,
				"connection_mode":   map[string]any{"warehouse": "cloud"},
			}))
		})

		t.Run("version 1 refuses an account "+name, func(t *testing.T) {
			t.Parallel()
			errors := v1.ValidateConfig(map[string]any{
				"rudder_account_id": value,
				"site_id":           "site-id-1",
				"api_key":           "api-key-1",
				"app_api_key":       "app-api-key-1",
				"region":            "US",
			})
			assert.Equal(t, []definitions.ConfigError{{
				Path:    "/rudder_account_id",
				Message: `unknown config field "rudder_account_id"`,
			}}, errors)
		})
	}

	t.Run("version 2 requires the account", func(t *testing.T) {
		t.Parallel()
		errors := v2.ValidateConfig(map[string]any{})
		require.Len(t, errors, 1)
		assert.Equal(t, "/rudder_account_id", errors[0].Path)
		assert.Contains(t, errors[0].Message, "required")
	})

	for _, key := range []string{"site_id", "api_key", "app_api_key", "region"} {
		t.Run("version 2 refuses "+key, func(t *testing.T) {
			t.Parallel()
			errors := v2.ValidateConfig(map[string]any{
				"rudder_account_id": "#account:cio-audience",
				key:                 "value-1",
			})
			assert.Equal(t, []definitions.ConfigError{{
				Path:    "/" + key,
				Message: `unknown config field "` + key + `"`,
			}}, errors)
		})
	}
}

func TestDefinitionV2ConversionRoundTrip(t *testing.T) {
	t.Parallel()

	def := customerioaudience.NewDefinitionV2()
	testutil.AssertConversion(t, def.Properties, []testutil.ConversionCase{
		{
			Name:      "minimal",
			LocalJSON: `{"rudder_account_id": "acc-1"}`,
			APIJSON:   `{"rudderAccountId": "acc-1"}`,
		},
		{
			Name: "full with connection mode and consent",
			LocalJSON: `{
				"rudder_account_id": "acc-1",
				"connection_mode": {"warehouse": "cloud"},
				"consent_management": {
					"warehouse": [
						{
							"provider": "custom",
							"resolution_strategy": "and",
							"consents": ["one_warehouse", "two_warehouse"]
						}
					]
				}
			}`,
			APIJSON: `{
				"rudderAccountId": "acc-1",
				"connectionMode": {"warehouse": "cloud"},
				"consentManagement": {
					"warehouse": [
						{
							"provider": "custom",
							"resolutionStrategy": "and",
							"consents": [
								{"consent": "one_warehouse"},
								{"consent": "two_warehouse"}
							]
						}
					]
				}
			}`,
		},
	})
}
