package customerio_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/specs"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/customerio"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/testutil"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/secret"
)

func TestNewDefinitionMetadata(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerio.NewDefinition()))

	registered, err := registry.Get("customerio", 1)
	require.NoError(t, err)

	assert.Equal(t, "customerio", registered.Type)
	assert.Equal(t, "CUSTOMERIO", registered.APIType)
	assert.Equal(t, int64(1), registered.Version)
	assert.Equal(t, []string{"api_key", "site_id"}, registered.SecretKeys())

	expectedSourceTypes := []string{
		"android", "android_kotlin", "ios", "ios_swift", "web",
		"unity", "cloud", "react_native", "flutter", "cordova", "warehouse",
	}
	assert.Equal(t, expectedSourceTypes, registered.SupportedSourceTypes())

	assert.NotContains(t, registered.SupportedSourceTypes(), "amp")
	assert.NotContains(t, registered.SupportedSourceTypes(), "shopify")

	// db-config.json narrows syncBehaviours to upsert and mirror and declares no
	// visual mapper.
	assert.Equal(t, []string{"upsert", "mirror"}, registered.SyncBehaviours())
	assert.False(t, registered.SupportsVisualMapper())

	expectedModes := map[string][]string{
		"android":        {"cloud", "device"},
		"android_kotlin": {"cloud"},
		"ios":            {"cloud", "device"},
		"ios_swift":      {"cloud"},
		"web":            {"cloud", "device"},
		"unity":          {"cloud"},
		"cloud":          {"cloud"},
		"react_native":   {"cloud"},
		"flutter":        {"cloud"},
		"cordova":        {"cloud"},
		"warehouse":      {"cloud"},
	}
	credentials := []string{"api_key", "site_id"}
	for sourceType, want := range expectedModes {
		modes, err := registered.ConnectionModes(sourceType)
		require.NoError(t, err)
		assert.Equal(t, want, modes, sourceType)

		for _, mode := range modes {
			if sourceType == "web" && mode == "device" {
				continue
			}
			assert.Equal(t, credentials, registered.ConnectionRequiredKeys(sourceType, mode), sourceType+"/"+mode)
		}
	}
	// web device mode's requirement also depends on sdk_version, which only the
	// config validators can see.
	assert.Nil(t, registered.ConnectionRequiredKeys("web", "device"))

	assert.Equal(t, map[string][]string{
		"auto_track_device_attributes/android":         {"android"},
		"auto_track_device_attributes/ios":             {"ios"},
		"background_queue_min_number_of_tasks/android": {"android"},
		"background_queue_seconds_delay/android":       {"android"},
		"anonymous_in_app/web":                         {"web"},
		"data_use_in_app/web":                          {"web"},
		"sdk_version/web":                              {"web"},
		"send_page_name_in_sdk/web":                    {"web"},
		"write_key/web":                                {"web"},
	}, registered.GatedKeyPaths())

	byAPI, err := registry.GetByAPIType("CUSTOMERIO", 1)
	require.NoError(t, err)
	assert.Equal(t, registered, byAPI)
}

func TestCustomerioConfigValidation(t *testing.T) {
	t.Parallel()

	registered := registeredCustomerioDefinition(t)

	for _, tc := range []struct {
		name string
		key  string
		path string
	}{
		{name: "missing site_id", key: "site_id", path: "/site_id"},
		{name: "missing api_key", key: "api_key", path: "/api_key"},
		{name: "missing datacenter", key: "datacenter", path: "/datacenter"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			config := minimalConfig()
			delete(config, tc.key)

			errors := registered.ValidateConfig(config)
			require.NotEmpty(t, errors)
			assert.Equal(t, tc.path, errors[0].Path)
			assert.Contains(t, errors[0].Message, "required")
		})
	}

	t.Run("web device v2 accepts write key without server credentials", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(map[string]any{
			"datacenter":              "US",
			"user_id_identifier_type": "id",
			"sdk_version":             map[string]any{"web": "v2"},
			"write_key":               map[string]any{"web": "customerio-write-key"},
			"connection_mode":         map[string]any{"web": "device"},
		})
		assert.Empty(t, errors)
	})

	t.Run("web device v2 requires write key block", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(map[string]any{
			"datacenter":              "US",
			"user_id_identifier_type": "id",
			"sdk_version":             map[string]any{"web": "v2"},
			"connection_mode":         map[string]any{"web": "device"},
		})

		require.NotEmpty(t, errors)
		assertValidationPaths(t, errors, "/write_key")
	})

	t.Run("web device v2 requires write key value", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(map[string]any{
			"datacenter":              "US",
			"user_id_identifier_type": "id",
			"sdk_version":             map[string]any{"web": "v2"},
			"write_key":               map[string]any{},
			"connection_mode":         map[string]any{"web": "device"},
		})

		require.NotEmpty(t, errors)
		assertValidationPaths(t, errors, "/write_key/web")
	})

	t.Run("web device v1 requires site id", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(map[string]any{
			"datacenter":              "US",
			"user_id_identifier_type": "id",
			"sdk_version":             map[string]any{"web": "v1"},
			"connection_mode":         map[string]any{"web": "device"},
		})

		require.NotEmpty(t, errors)
		assertValidationPaths(t, errors, "/site_id")
	})

	t.Run("cloud mode requires api key", func(t *testing.T) {
		t.Parallel()

		config := minimalConfig()
		delete(config, "api_key")
		config["connection_mode"] = map[string]any{"web": "cloud"}

		errors := registered.ValidateConfig(config)
		require.NotEmpty(t, errors)
		assertValidationPaths(t, errors, "/api_key")
	})

	t.Run("web device v2 plus another source requires api key", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(map[string]any{
			"site_id":                 "site-id-1",
			"datacenter":              "US",
			"user_id_identifier_type": "id",
			"sdk_version":             map[string]any{"web": "v2"},
			"write_key":               map[string]any{"web": "customerio-write-key"},
			"connection_mode": map[string]any{
				"web":     "device",
				"android": "cloud",
			},
		})

		require.NotEmpty(t, errors)
		assertValidationPaths(t, errors, "/api_key")
	})

	t.Run("web device v2 plus another source requires site id", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(map[string]any{
			"api_key":                 "api-key-1",
			"datacenter":              "US",
			"user_id_identifier_type": "id",
			"sdk_version":             map[string]any{"web": "v2"},
			"write_key":               map[string]any{"web": "customerio-write-key"},
			"connection_mode": map[string]any{
				"web": "device",
				"ios": "device",
			},
		})

		require.NotEmpty(t, errors)
		assertValidationPaths(t, errors, "/site_id")
	})

	// An explicit empty value survives defaulting and is sent as-is, where
	// upstream's enum rejects it.
	t.Run("sdk version rejects unsupported value", func(t *testing.T) {
		t.Parallel()

		for _, value := range []string{"v3", ""} {
			config := minimalConfig()
			config["sdk_version"] = map[string]any{"web": value}

			errors := registered.ValidateConfig(config)
			require.NotEmpty(t, errors, value)
			assertValidationPaths(t, errors, "/sdk_version/web")
		}
	})

	// schema.json gives writeKey.web no template branch, so a template is judged
	// as a literal: accepted within the limit, rejected past it.
	t.Run("write key template gets no length exemption", func(t *testing.T) {
		t.Parallel()

		config := minimalConfig()
		config["write_key"] = map[string]any{"web": "{{ config.writeKey || customerio-write-key }}"}
		assert.Empty(t, registered.ValidateConfig(config))

		config["write_key"] = map[string]any{"web": "{{ config.writeKey || " + strings.Repeat("w", 100) + " }}"}
		errors := registered.ValidateConfig(config)
		require.NotEmpty(t, errors)
		assertValidationPaths(t, errors, "/write_key/web")
	})

	t.Run("write key rejects values over 100 characters", func(t *testing.T) {
		t.Parallel()

		config := minimalConfig()
		config["write_key"] = map[string]any{"web": strings.Repeat("w", 101)}

		errors := registered.ValidateConfig(config)
		require.NotEmpty(t, errors)
		assertValidationPaths(t, errors, "/write_key/web")
	})

	t.Run("write key rejects line breaks", func(t *testing.T) {
		t.Parallel()

		config := minimalConfig()
		config["write_key"] = map[string]any{"web": "bad\nkey"}

		errors := registered.ValidateConfig(config)
		require.NotEmpty(t, errors)
		assertValidationPaths(t, errors, "/write_key/web")
	})

	t.Run("omitted web sdk version defaults to v2", func(t *testing.T) {
		t.Parallel()

		assert.Equal(t, map[string]any{
			"web": "v2",
		}, registered.ApplyDefaults(map[string]any{
			"sdk_version": map[string]any{},
		})["sdk_version"])
	})

	t.Run("web device with empty sdk version uses v2 requiredness", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(map[string]any{
			"datacenter":              "US",
			"user_id_identifier_type": "id",
			"sdk_version":             map[string]any{},
			"write_key":               map[string]any{"web": "customerio-write-key"},
			"connection_mode":         map[string]any{"web": "device"},
		})

		assert.Empty(t, errors)
	})

	// An omitted sdk_version block is sent absent, which upstream's conditionals
	// and the web SDK both read as v1, despite the v2 schema default.
	t.Run("web device with omitted sdk version requires site id", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(map[string]any{
			"datacenter":              "US",
			"user_id_identifier_type": "id",
			"write_key":               map[string]any{"web": "customerio-write-key"},
			"connection_mode":         map[string]any{"web": "device"},
		})

		require.Len(t, errors, 1)
		assert.Equal(t, "/site_id", errors[0].Path)
	})

	t.Run("web device with omitted sdk version needs no write key", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(map[string]any{
			"site_id":                 "site-id-1",
			"datacenter":              "US",
			"user_id_identifier_type": "id",
			"connection_mode":         map[string]any{"web": "device"},
		})

		assert.Empty(t, errors)
	})

	t.Run("valid minimal config", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(minimalConfig())
		assert.Empty(t, errors)
	})

	t.Run("valid full config", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(fullConfig())
		assert.Empty(t, errors)
	})

	t.Run("valid example yaml config", func(t *testing.T) {
		t.Parallel()

		errors := registered.ValidateConfig(exampleConfig())
		assert.Empty(t, errors)
	})

	t.Run("invalid datacenter rejected", func(t *testing.T) {
		t.Parallel()

		config := minimalConfig()
		config["datacenter"] = "APAC"

		errors := registered.ValidateConfig(config)
		require.NotEmpty(t, errors)
		assert.Equal(t, "/datacenter", errors[0].Path)
		assert.Contains(t, errors[0].Message, "must be one of")
	})

	// schema.json declares a plain enum with no {{ … || … }} branch, so a
	// templated value would be stored verbatim and rejected by the backend.
	t.Run("datacenter rejects dynamic values", func(t *testing.T) {
		t.Parallel()

		for _, value := range []string{
			"{{ .CUSTOMERIO_DATACENTER }}",
			`{{ .CUSTOMERIO_DATACENTER || US }}`,
			"env.CUSTOMERIO_DATACENTER",
		} {
			config := minimalConfig()
			config["datacenter"] = value

			errors := registered.ValidateConfig(config)
			require.NotEmpty(t, errors, value)
			assert.Equal(t, "/datacenter", errors[0].Path)
		}
	})

	t.Run("single line fields reject invalid literals", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			field string
			value any
			path  string
		}{
			{field: "site_id", value: "bad\nsite", path: "/site_id"},
			{field: "api_key", value: "bad\nkey", path: "/api_key"},
			{field: "device_token_event_name", value: "bad\nevent", path: "/device_token_event_name"},
			{field: "background_queue_min_number_of_tasks", value: map[string]any{"android": "bad\n10"}, path: "/background_queue_min_number_of_tasks/android"},
			{field: "background_queue_seconds_delay", value: map[string]any{"android": "bad\n30"}, path: "/background_queue_seconds_delay/android"},
			{field: "event_filtering", value: map[string]any{"whitelist": []any{"bad\nevent"}}, path: "/event_filtering/whitelist/0"},
		}

		for _, tc := range cases {
			config := minimalConfig()
			config[tc.field] = tc.value

			errors := registered.ValidateConfig(config)
			require.NotEmpty(t, errors, tc.field)
			assert.Equal(t, tc.path, errors[0].Path)
		}
	})

	t.Run("pattern fields accept templates", func(t *testing.T) {
		t.Parallel()

		config := minimalConfig()
		config["site_id"] = "{{ config.siteID || site-id-1 }}"
		config["api_key"] = "{{ config.apiKey || api-key-1 }}"
		config["device_token_event_name"] = "{{ config.event || Device Token Registered }}"
		config["background_queue_min_number_of_tasks"] = map[string]any{"android": "{{ config.minTasks || 10 }}"}
		config["background_queue_seconds_delay"] = map[string]any{"android": "{{ config.delay || 30 }}"}
		config["event_filtering"] = map[string]any{"whitelist": []any{"{{ config.event || Product Purchased }}"}}

		errors := registered.ValidateConfig(config)
		assert.Empty(t, errors)
	})

	t.Run("event filtering rejects whitelist and blacklist together", func(t *testing.T) {
		t.Parallel()

		config := minimalConfig()
		config["event_filtering"] = map[string]any{
			"whitelist": []any{"Product Purchased"},
			"blacklist": []any{"Password Reset"},
		}

		errors := registered.ValidateConfig(config)
		require.NotEmpty(t, errors)
		assertValidationPaths(t, errors, "/event_filtering/whitelist", "/event_filtering/blacklist")
	})

	t.Run("legacy consent blocks are not supported keys", func(t *testing.T) {
		t.Parallel()

		for _, key := range []string{"one_trust_cookie_categories", "ketch_consent_purposes"} {
			config := minimalConfig()
			config[key] = map[string]any{"web": []any{}}

			errors := registered.ValidateConfig(config)
			require.NotEmpty(t, errors, key)
			assert.Equal(t, "/"+key, errors[0].Path)
			assert.Contains(t, errors[0].Message, "unknown config field")
		}
	})

	t.Run("unknown key rejected", func(t *testing.T) {
		t.Parallel()

		config := minimalConfig()
		config["not_a_field"] = true

		errors := registered.ValidateConfig(config)
		require.NotEmpty(t, errors)
		assert.Equal(t, "/not_a_field", errors[0].Path)
		assert.Contains(t, errors[0].Message, "unknown config field")
	})

	t.Run("invalid consent provider rejected", func(t *testing.T) {
		t.Parallel()

		config := minimalConfig()
		config["consent_management"] = map[string]any{
			"ios_swift": []any{map[string]any{"provider": "unknown"}},
		}

		errors := registered.ValidateConfig(config)
		require.Len(t, errors, 1)
		assert.Equal(t, "/consent_management/ios_swift/0/provider", errors[0].Path)
		assert.Contains(t, errors[0].Message, "'provider' must be one of")
	})

	t.Run("duplicate consent provider rejected", func(t *testing.T) {
		t.Parallel()

		config := minimalConfig()
		config["consent_management"] = map[string]any{
			"web": []any{
				map[string]any{"provider": "oneTrust"},
				map[string]any{"provider": "oneTrust"},
			},
		}

		errors := registered.ValidateConfig(config)
		require.Len(t, errors, 1)
		assert.Equal(t, "/consent_management/web/1/provider", errors[0].Path)
	})

	t.Run("custom consent provider requires resolution strategy", func(t *testing.T) {
		t.Parallel()

		config := minimalConfig()
		config["consent_management"] = map[string]any{
			"cloud": []any{map[string]any{"provider": "custom"}},
		}

		errors := registered.ValidateConfig(config)
		require.Len(t, errors, 1)
		assert.Equal(t, "/consent_management/cloud/0/resolution_strategy", errors[0].Path)
	})
	// connection_mode legality is per source type, taken from this definition's
	// own ConnectionModes map rather than a shared enum.
	t.Run("connection_mode accepts a supported mode", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"connection_mode": map[string]any{"web": "cloud"},
		})

		for _, err := range errors {
			assert.NotEqual(t, "/connection_mode/web", err.Path)
		}
	})

	t.Run("connection_mode rejects an unsupported mode", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(map[string]any{
			"connection_mode": map[string]any{"web": "hybrid"},
		})

		var found bool
		for _, err := range errors {
			if err.Path == "/connection_mode/web" {
				found = true
				assert.Contains(t, err.Message, "must be one of")
			}
		}
		assert.True(t, found, "expected /connection_mode/web to be rejected")
	})

}

func TestCustomerioConversionRoundTrip(t *testing.T) {
	t.Parallel()

	def := customerio.NewDefinition()
	testutil.AssertConversion(t, def.Properties, []testutil.ConversionCase{
		{
			Name: "minimal",
			LocalJSON: `{
				"site_id": "site-id-1",
				"api_key": "api-key-1",
				"datacenter": "US"
			}`,
			APIJSON: `{
				"siteID": "site-id-1",
				"apiKey": "api-key-1",
				"datacenter": "US"
			}`,
		},
		{
			Name: "full sdk and cloud config",
			LocalJSON: `{
				"site_id": "site-id-1",
				"api_key": "api-key-1",
				"device_token_event_name": "Device Token Registered",
				"datacenter": "EU",
				"sdk_version": {"web": "v2"},
				"write_key": {"web": "customerio-write-key"},
				"anonymous_in_app": {"web": true},
				"send_page_name_in_sdk": {"web": true},
				"data_use_in_app": {"web": false},
				"auto_track_device_attributes": {"android": true, "ios": true},
				"background_queue_min_number_of_tasks": {"android": "10"},
				"background_queue_seconds_delay": {"android": "30"}
			}`,
			APIJSON: `{
				"siteID": "site-id-1",
				"apiKey": "api-key-1",
				"deviceTokenEventName": "Device Token Registered",
				"datacenter": "EU",
				"sdkVersion": {"web": "v2"},
				"writeKey": {"web": "customerio-write-key"},
				"anonymousInApp": {"web": true},
				"sendPageNameInSDK": {"web": true},
				"dataUseInApp": {"web": false},
				"autoTrackDeviceAttributes": {"android": true, "ios": true},
				"backgroundQueueMinNumberOfTasks": {"android": "10"},
				"backgroundQueueSecondsDelay": {"android": "30"}
			}`,
		},
		{
			Name: "event filtering whitelist",
			LocalJSON: `{
				"site_id": "site-id-1",
				"api_key": "api-key-1",
				"datacenter": "US",
				"event_filtering": {"whitelist": ["Product Purchased", "Signed Up"]}
			}`,
			APIJSON: `{
				"siteID": "site-id-1",
				"apiKey": "api-key-1",
				"datacenter": "US",
				"whitelistedEvents": [{"eventName": "Product Purchased"}, {"eventName": "Signed Up"}],
				"eventFilteringOption": "whitelistedEvents"
			}`,
		},
		{
			Name: "event filtering blacklist",
			LocalJSON: `{
				"site_id": "site-id-1",
				"api_key": "api-key-1",
				"datacenter": "US",
				"event_filtering": {"blacklist": ["Password Reset"]}
			}`,
			APIJSON: `{
				"siteID": "site-id-1",
				"apiKey": "api-key-1",
				"datacenter": "US",
				"blacklistedEvents": [{"eventName": "Password Reset"}],
				"eventFilteringOption": "blacklistedEvents"
			}`,
		},
		{
			Name: "consent source boundary mappings",
			LocalJSON: `{
				"site_id": "site-id-1",
				"api_key": "api-key-1",
				"datacenter": "US",
				"consent_management": {
					"android_kotlin": [{"provider": "oneTrust"}],
					"ios_swift": [{"provider": "ketch"}],
					"react_native": [{"provider": "iubenda"}]
				}
			}`,
			APIJSON: `{
				"siteID": "site-id-1",
				"apiKey": "api-key-1",
				"datacenter": "US",
				"consentManagement": {
					"androidKotlin": [{"provider": "oneTrust"}],
					"iosSwift": [{"provider": "ketch"}],
					"reactnative": [{"provider": "iubenda"}]
				}
			}`,
		},
		testutil.WarehouseSettings,
	})
}

// api_key is wrapped write-only even though db-config lists no secretKeys,
// because terraform marks it Sensitive and it is a real credential. The API does
// return apiKey, so remote state holds an always-unknown secret and re-apply
// re-sends it — the same churn every write-only key has.
func TestCustomerioAPIKeyIsWrappedAsSecret(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerio.NewDefinition()))

	h := destination.NewHandler(nil, registry)

	extracted, err := h.Impl.ExtractResourcesFromSpec("destinations/customerio.yaml", &destination.DestinationSpec{
		ID:                "customerio-production",
		DisplayName:       "Customer.io Production",
		Type:              "customerio",
		Enabled:           true,
		DefinitionVersion: lo.ToPtr[int64](1),
		Config: map[string]any{
			"site_id":    "site-id-1",
			"api_key":    "customerio-api-key",
			"datacenter": "US",
		},
	})
	require.NoError(t, err)

	resource := extracted["customerio-production"]
	require.NotNil(t, resource)
	siteID, ok := resource.Config["site_id"].(*secret.String)
	require.True(t, ok, "site_id must be wrapped as a secret")
	assert.Equal(t, "site-id-1", siteID.Reveal())

	wrapped, ok := resource.Config["api_key"].(*secret.String)
	require.True(t, ok, "api_key must be wrapped as a secret")
	assert.Equal(t, "customerio-api-key", wrapped.Reveal())
	assert.NotContains(t, fmt.Sprintf("%v", wrapped), "customerio-api-key")

	// The API returns apiKey, so remote state carries it — as an unknown secret.
	remote := &destination.RemoteDestination{Destination: &client.Destination{
		ID:         "dst-customerio",
		ExternalID: "customerio-production",
		Name:       "Customer.io Production",
		Type:       "CUSTOMERIO",
		Version:    1,
		IsEnabled:  true,
		Config:     []byte(`{"siteID":"site-id-1","apiKey":"customerio-api-key","datacenter":"US"}`),
	}}

	remoteResource, _, err := h.Impl.MapRemoteToState(remote, urnResolver{})
	require.NoError(t, err)
	remoteKey, ok := remoteResource.Config["api_key"].(*secret.String)
	require.True(t, ok)
	assert.True(t, remoteKey.IsUnknown(),
		"a returned value wrapped as a secret reads back unknown, so every plan re-applies it")
	remoteSiteID, ok := remoteResource.Config["site_id"].(*secret.String)
	require.True(t, ok)
	assert.True(t, remoteSiteID.IsUnknown(),
		"the API returns siteID, but marking it secret makes it read back unknown — so it re-applies on every plan")

	entities, _, err := h.Impl.FormatForExport(map[string]*destination.RemoteDestination{
		"customerio-production": {Destination: &client.Destination{
			ID:        "dst-customerio",
			Name:      "Customer.io Production",
			Type:      "CUSTOMERIO",
			Version:   1,
			IsEnabled: true,
			Config:    []byte(`{"siteID":"site-id-1","apiKey":"customerio-api-key","datacenter":"US"}`),
		}},
	}, nil, urnResolver{})
	require.NoError(t, err)
	require.Len(t, entities, 1)

	spec, ok := entities[0].Content.(*specs.Spec)
	require.True(t, ok)
	config, ok := spec.Spec["config"].(map[string]any)
	require.True(t, ok)
	assert.NotEqual(t, "customerio-api-key", config["api_key"], "export must not leak the raw key")
	assert.NotEqual(t, "site-id-1", config["site_id"], "export must not leak the raw site id")
}

func registeredCustomerioDefinition(t *testing.T) *definitions.RegisteredDefinition {
	t.Helper()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerio.NewDefinition()))
	registered, err := registry.Get("customerio", 1)
	require.NoError(t, err)
	return registered
}

func minimalConfig() map[string]any {
	return map[string]any{
		"site_id":                 "site-id-1",
		"api_key":                 "api-key-1",
		"datacenter":              "US",
		"user_id_identifier_type": "id",
	}
}

func fullConfig() map[string]any {
	return map[string]any{
		"site_id":                              "site-id-1",
		"api_key":                              "api-key-1",
		"device_token_event_name":              "Device Token Registered",
		"datacenter":                           "EU",
		"user_id_identifier_type":              "email",
		"connection_mode":                      map[string]any{"web": "cloud"},
		"sdk_version":                          map[string]any{"web": "v2"},
		"write_key":                            map[string]any{"web": "customerio-write-key"},
		"anonymous_in_app":                     map[string]any{"web": true},
		"send_page_name_in_sdk":                map[string]any{"web": true},
		"data_use_in_app":                      map[string]any{"web": false},
		"auto_track_device_attributes":         map[string]any{"android": true, "ios": true},
		"background_queue_min_number_of_tasks": map[string]any{"android": "10"},
		"background_queue_seconds_delay":       map[string]any{"android": "30"},
		"event_filtering": map[string]any{
			"whitelist": []any{"Product Purchased", "Signed Up"},
		},
		"consent_management": map[string]any{
			"web": []any{
				map[string]any{
					"provider": "oneTrust",
					"consents": []any{"analytics"},
				},
			},
			"cloud": []any{
				map[string]any{
					"provider":            "custom",
					"resolution_strategy": "and",
					"consents":            []any{"marketing", "analytics"},
				},
			},
		},
	}
}

func exampleConfig() map[string]any {
	return map[string]any{
		"site_id":                 "cio-site-id",
		"api_key":                 "cio-api-key",
		"datacenter":              "US",
		"user_id_identifier_type": "id",
		"device_token_event_name": "Device Token Registered",
		"sdk_version":             map[string]any{"web": "v1"},
		"send_page_name_in_sdk":   map[string]any{"web": true},
		// data_use_in_app is a v1 SDK setting; upstream currently accepts it on v2,
		// so this remains documentation rather than a stricter CLI validation rule.
		"data_use_in_app": map[string]any{"web": false},
		"auto_track_device_attributes": map[string]any{
			"android": true,
			"ios":     true,
		},
		"background_queue_min_number_of_tasks": map[string]any{"android": "10"},
		"background_queue_seconds_delay":       map[string]any{"android": "30"},
		"event_filtering": map[string]any{
			"whitelist": []any{"Product Purchased", "Signed Up"},
		},
		"consent_management": map[string]any{
			"web": []any{
				map[string]any{
					"provider": "oneTrust",
					"consents": []any{"analytics"},
				},
			},
		},
	}
}

func assertValidationPaths(t *testing.T, errors []definitions.ConfigError, paths ...string) {
	t.Helper()

	byPath := map[string]struct{}{}
	for _, err := range errors {
		byPath[err.Path] = struct{}{}
	}
	for _, path := range paths {
		assert.Contains(t, byPath, path)
	}
}

type urnResolver struct{}

func (urnResolver) GetURNByID(string, string) (string, error) {
	return "", resources.ErrRemoteResourceExternalIdNotFound
}

func (urnResolver) ResolveToReference(string, string) (string, error) {
	return "", resources.ErrRemoteResourceExternalIdNotFound
}

// api_version and user_id_identifier_type are the v2 API path. Both are declared
// by schema.json and db-config but were unmodelled, so update erased whatever the
// UI had set, and the v2 path was unreachable from IaC.
func TestCustomerioAPIVersionKeys(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerio.NewDefinition()))
	registered, err := registry.Get("customerio", 1)
	require.NoError(t, err)

	base := func(extra map[string]any) map[string]any {
		cfg := map[string]any{"site_id": "site-1", "api_key": "key-1", "datacenter": "US"}
		for k, v := range extra {
			cfg[k] = v
		}
		return cfg
	}

	t.Run("v2 requires user_id_identifier_type", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(base(map[string]any{"api_version": "v2"}))

		require.Len(t, errors, 1)
		assert.Equal(t, "/user_id_identifier_type", errors[0].Path)
	})

	t.Run("v2 satisfied by user_id_identifier_type", func(t *testing.T) {
		t.Parallel()
		assert.Empty(t, registered.ValidateConfig(base(map[string]any{
			"api_version":             "v2",
			"user_id_identifier_type": "email",
		})))
	})

	t.Run("v1 does not require it", func(t *testing.T) {
		t.Parallel()
		assert.Empty(t, registered.ValidateConfig(base(map[string]any{"api_version": "v1"})))
	})

	t.Run("omitted api_version defaults to v2", func(t *testing.T) {
		t.Parallel()
		errors := registered.ValidateConfig(base(nil))

		require.Len(t, errors, 1)
		assert.Equal(t, "/user_id_identifier_type", errors[0].Path)
	})

	t.Run("invalid enum values rejected", func(t *testing.T) {
		t.Parallel()
		for key, bad := range map[string]string{
			"api_version":             "v3",
			"user_id_identifier_type": "username",
		} {
			cfg := base(map[string]any{key: bad})
			if key == "user_id_identifier_type" {
				cfg["api_version"] = "v2"
			}
			errors := registered.ValidateConfig(cfg)
			require.NotEmpty(t, errors, key)
			assert.Equal(t, "/"+key, errors[0].Path, key)
		}
	})

	t.Run("api_version round-trips to the API key", func(t *testing.T) {
		t.Parallel()
		testutil.AssertConversion(t, customerio.NewDefinition().Properties, []testutil.ConversionCase{
			{
				Name: "v2 api path",
				LocalJSON: `{
					"site_id": "site-1",
					"api_version": "v2",
					"user_id_identifier_type": "email"
				}`,
				APIJSON: `{
					"siteID": "site-1",
					"apiVersion": "v2",
					"userIdIdentifierType": "email"
				}`,
			},
		})
	})
}

// A DESTINATION_CUSTOMERIO_API_KEY account supplies site_id, api_key and
// datacenter at delivery, so a config that links one needs none of them. The
// config model accepts each beside the link: refusing an account secret there
// is the destination rule's job, since only the accounts registry knows which
// keys are secret.
func TestCustomerioLinkedAccount(t *testing.T) {
	t.Parallel()

	registered := registeredCustomerioDefinition(t)
	linked := func() map[string]any {
		return map[string]any{
			"rudder_account_id":       "#account:cio-prod",
			"user_id_identifier_type": "id",
		}
	}

	t.Run("needs no credentials", func(t *testing.T) {
		t.Parallel()

		assert.Empty(t, registered.ValidateConfig(linked()))
	})

	for _, key := range []string{"site_id", "api_key", "datacenter"} {
		t.Run("accepts "+key+" beside the account", func(t *testing.T) {
			t.Parallel()

			config := linked()
			config[key] = minimalConfig()[key]

			assert.Empty(t, registered.ValidateConfig(config))
		})
	}

	t.Run("still requires datacenter without an account", func(t *testing.T) {
		t.Parallel()

		config := minimalConfig()
		delete(config, "datacenter")

		assert.Equal(t, []definitions.ConfigError{{
			Path:    "/datacenter",
			Message: "'datacenter' is required when 'rudder_account_id' is not specified",
		}}, registered.ValidateConfig(config))
	})

	t.Run("a warehouse source connects without the account's keys", func(t *testing.T) {
		t.Parallel()

		assert.Empty(t, registered.RequiredKeysToConnect("warehouse", linked()))
		assert.Equal(t, []string{"api_key", "site_id"}, registered.RequiredKeysToConnect("warehouse", minimalConfig()))
	})

	t.Run("round trips rudderAccountId", func(t *testing.T) {
		t.Parallel()

		local := map[string]any{"rudder_account_id": "acc-1", "user_id_identifier_type": "id"}
		api, err := registered.LocalToAPI(local)
		require.NoError(t, err)
		assert.Equal(t, "acc-1", api["rudderAccountId"])

		back, err := registered.APIToLocal(api)
		require.NoError(t, err)
		assert.Equal(t, local, back)
	})
}
