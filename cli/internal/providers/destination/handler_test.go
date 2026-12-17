package destination_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/importmanifest"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/specs"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/accounts"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/converter"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/customerio"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/s3"
	ttypes "github.com/rudderlabs/rudder-iac/cli/internal/providers/transformations/types"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/secret"
	"github.com/rudderlabs/rudder-iac/cli/internal/syncer/differ"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- test helpers ---

// newTestClient builds a *client.Client pointed at the httptest server.
func newTestClient(t *testing.T, baseURL string) *client.Client {
	t.Helper()
	c, err := client.New("test-token", client.WithBaseURL(baseURL))
	require.NoError(t, err)
	return c
}

// testRegistry builds a registry with a webhook and a GA4 definition, mirroring
// the shapes in definitions/export_test.go (which are only visible inside the
// definitions package's own test binary).
func testRegistry(t *testing.T) *definitions.Registry {
	t.Helper()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(webhookTestDefinition()))
	require.NoError(t, registry.Register(ga4TestDefinition()))
	require.NoError(t, registry.Register(eventFilteringTestDefinition()))
	return registry
}

func eventFilteringTestDefinition() *definitions.DestinationDefinition {
	return &definitions.DestinationDefinition{
		Type:        "FILTERED",
		DisplayName: "Test",
		Version:     1,
		Properties: []converter.ConfigProperty{
			converter.Simple("trackingID", "tracking_id"),
			converter.ArrayWithStrings("whitelistedEvents", "eventName", "event_filtering.whitelist"),
			converter.ArrayWithStrings("blacklistedEvents", "eventName", "event_filtering.blacklist"),
			converter.Discriminator("eventFilteringOption", converter.DiscriminatorValues{
				"event_filtering.whitelist": "whitelistedEvents",
				"event_filtering.blacklist": "blacklistedEvents",
			}),
		},
		NewConfig: func() any {
			return &struct {
				TrackingID     string `mapstructure:"tracking_id" validate:"required"`
				EventFiltering *struct {
					Whitelist []string `mapstructure:"whitelist" validate:"omitempty,excluded_with=Blacklist"`
					Blacklist []string `mapstructure:"blacklist" validate:"omitempty,excluded_with=Whitelist"`
				} `mapstructure:"event_filtering"`
			}{}
		},
		SourceTypes: []string{"web"},
		ConnectionModes: map[string][]string{
			"web": {"cloud"},
		},
	}
}

func webhookTestDefinition() *definitions.DestinationDefinition {
	return &definitions.DestinationDefinition{
		Type:        "WEBHOOK",
		DisplayName: "Test",
		Version:     1,
		Properties: []converter.ConfigProperty{
			converter.Simple("webhookUrl", "webhook_url"),
		},
		NewConfig: func() any {
			return &struct {
				WebhookURL string `mapstructure:"webhook_url" validate:"required"`
			}{}
		},
		SourceTypes: []string{"web"},
		ConnectionModes: map[string][]string{
			"web": {"cloud"},
		},
	}
}

// defaultsTestDefinition carries `default` tags so the handler's enrichment of
// local specs can be asserted independently of any real destination.
func defaultsTestDefinition() *definitions.DestinationDefinition {
	return &definitions.DestinationDefinition{
		Type:        "DEFAULTED",
		DisplayName: "Test",
		Version:     1,
		Properties: []converter.ConfigProperty{
			converter.Simple("apiSecret", "api_secret"),
			converter.Simple("mode", "mode"),
			converter.Simple("debugMode", "debug_mode"),
			converter.Simple("sendUserId", "send_user_id"),
		},
		SecretKeys: []string{"api_secret"},
		NewConfig: func() any {
			return &struct {
				APISecret  string `mapstructure:"api_secret" validate:"required"`
				Mode       string `mapstructure:"mode" default:"cloud"`
				DebugMode  *bool  `mapstructure:"debug_mode" default:"true"`
				SendUserID *bool  `mapstructure:"send_user_id" default:"false"`
			}{}
		},
		SourceTypes:     []string{"web"},
		ConnectionModes: map[string][]string{"web": {"cloud"}},
	}
}

func ga4TestDefinition() *definitions.DestinationDefinition {
	return &definitions.DestinationDefinition{
		Type:        "GA4",
		DisplayName: "Test",
		Version:     1,
		Properties: []converter.ConfigProperty{
			converter.Simple("apiSecret", "api_secret"),
			converter.Simple("measurementId", "measurement_id"),
			converter.Simple("debugMode", "debug_mode"),
			converter.ArrayWithStrings("blacklistedEvents", "eventName", "blacklisted_events"),
			converter.Simple("advancedOptions", "advanced_options"),
		},
		SecretKeys: []string{"api_secret"},
		NewConfig: func() any {
			return &struct {
				APISecret         string         `mapstructure:"api_secret" validate:"required"`
				MeasurementID     string         `mapstructure:"measurement_id"`
				DebugMode         bool           `mapstructure:"debug_mode"`
				BlacklistedEvents []string       `mapstructure:"blacklisted_events"`
				AdvancedOptions   map[string]any `mapstructure:"advanced_options"`
			}{}
		},
		SourceTypes: []string{"web", "android"},
		ConnectionModes: map[string][]string{
			"web":     {"cloud", "device", "hybrid"},
			"android": {"cloud", "device"},
		},
	}
}

// resolvedRef builds a resolved PropertyRef simulating what the apply framework
// produces before calling Update.
func resolvedRef(urn, value string) *resources.PropertyRef {
	return &resources.PropertyRef{
		URN:        urn,
		Property:   "id",
		IsResolved: true,
		Value:      value,
	}
}

// urnResolver is a minimal URNResolver for MapRemoteToState tests.
type urnResolver struct {
	transformationURNByID map[string]string // remote ID -> URN
	accountURNByID        map[string]string // remote ID -> URN
}

func (r urnResolver) GetURNByID(resourceType string, remoteID string) (string, error) {
	if resourceType == ttypes.TransformationResourceType {
		if urn, ok := r.transformationURNByID[remoteID]; ok {
			return urn, nil
		}
		return "", resources.ErrRemoteResourceExternalIdNotFound
	}
	if resourceType == accounts.AccountResourceType {
		if urn, ok := r.accountURNByID[remoteID]; ok {
			return urn, nil
		}
		// The real collection holds only accounts that already carry an
		// external ID (LoadRemoteResources lists with WithHasExternalID(true)),
		// so an unadopted account is missing outright rather than present
		// without one. Answering ErrRemoteResourceExternalIdNotFound here would
		// hide that the remote mapping has to tolerate both.
		return "", resources.ErrRemoteResourceNotFound
	}
	return "", resources.ErrRemoteResourceExternalIdNotFound
}

func requireSecret(t *testing.T, config map[string]any, key string) *secret.String {
	t.Helper()
	v, ok := config[key]
	require.True(t, ok, "missing secret key %q", key)
	s, ok := v.(*secret.String)
	require.True(t, ok, "key %q: expected *secret.String, got %T", key, v)
	require.NotNil(t, s)
	return s
}

func TestHandlerImpl_ExtractResourcesFromSpec(t *testing.T) {

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, testRegistry(t))

		extracted, err := h.Impl.ExtractResourcesFromSpec("destinations/ga4.yaml", &destination.DestinationSpec{
			ID:                "ga4-production",
			DisplayName:       "Production GA4",
			Type:              "GA4",
			Enabled:           true,
			DefinitionVersion: lo.ToPtr[int64](1),
			Transformation:    "#transformation:my-transform",
			Config: map[string]any{
				"api_secret":     "secret",
				"measurement_id": "G-123",
			},
		})
		require.NoError(t, err)

		resource := extracted["ga4-production"]
		require.NotNil(t, resource)
		require.NotNil(t, resource.Transformation)
		require.NotNil(t, resource.Transformation.Resolve, "transformation ref must carry a resolver")

		assert.Equal(t, "ga4-production", resource.ID)
		assert.Equal(t, "Production GA4", resource.DisplayName)
		assert.Equal(t, "GA4", resource.Type)
		assert.True(t, resource.Enabled)
		assert.Equal(t, int64(1), resource.DefinitionVersion)
		assert.Equal(t, resources.URN("my-transform", ttypes.TransformationResourceType), resource.Transformation.URN)
		assert.Equal(t, "id", resource.Transformation.Property)

		assert.Equal(t, "G-123", resource.Config["measurement_id"], "non-secret keys stay plain strings")
		apiSecret := requireSecret(t, resource.Config, "api_secret")
		assert.False(t, apiSecret.IsUnknown())
		assert.Equal(t, "secret", apiSecret.Reveal())
	})

	t.Run("does not invent absent secret keys", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, testRegistry(t))

		extracted, err := h.Impl.ExtractResourcesFromSpec("destinations/ga4.yaml", &destination.DestinationSpec{
			ID:                "ga4-no-secret",
			DisplayName:       "GA4",
			Type:              "GA4",
			DefinitionVersion: lo.ToPtr[int64](1),
			Config:            map[string]any{"measurement_id": "G-1"},
		})
		require.NoError(t, err)

		resource := extracted["ga4-no-secret"]
		assert.NotContains(t, resource.Config, "api_secret", "absent secrets are not invented")
		assert.Equal(t, "G-1", resource.Config["measurement_id"])
	})

	// Covers the wiring: that enrichment runs here at all, and lands before
	// secret wrapping. Each definition asserts its own resulting config, e.g.
	// TestHTTPSpecMatchesRemoteStateWithDefaults.
	t.Run("applies declared config defaults", func(t *testing.T) {
		t.Parallel()

		registry := definitions.NewRegistry()
		require.NoError(t, registry.Register(defaultsTestDefinition()))
		h := destination.NewHandler(nil, registry)

		extracted, err := h.Impl.ExtractResourcesFromSpec("destinations/defaulted.yaml", &destination.DestinationSpec{
			ID:                "defaulted",
			Type:              "DEFAULTED",
			DefinitionVersion: lo.ToPtr[int64](1),
			Config: map[string]any{
				"api_secret": "secret",
				"debug_mode": true, // explicit value must survive
			},
		})
		require.NoError(t, err)

		resource := extracted["defaulted"]
		require.NotNil(t, resource)

		assert.Equal(t, true, resource.Config["debug_mode"], "explicit value wins over the default")
		assert.Equal(t, false, resource.Config["send_user_id"], "omitted default is filled")
		assert.Equal(t, "cloud", resource.Config["mode"], "omitted default is filled")

		apiSecret := requireSecret(t, resource.Config, "api_secret")
		assert.Equal(t, "secret", apiSecret.Reveal(), "defaults do not disturb secret wrapping")
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, testRegistry(t))

		_, err := h.Impl.ExtractResourcesFromSpec("destinations/bad.yaml", &destination.DestinationSpec{
			ID:                "bad",
			DisplayName:       "Bad",
			Type:              "GA4",
			DefinitionVersion: lo.ToPtr[int64](1),
			Transformation:    "#source:my-source", // wrong kind
			Config:            map[string]any{},
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid transformation reference")
	})

	t.Run("unregistered definition errors", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, definitions.NewRegistry())

		_, err := h.Impl.ExtractResourcesFromSpec("destinations/ga4.yaml", &destination.DestinationSpec{
			ID:                "ga4",
			DisplayName:       "GA4",
			Type:              "GA4",
			DefinitionVersion: lo.ToPtr[int64](1),
			Config:            map[string]any{},
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "getting destination definition")
	})
}

func TestHandlerImpl_Create(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	var createBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/v2/destinations", r.URL.Path)

		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		createBody = string(body)

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"destination": {
				"id": "dst-1",
				"externalId": "ga4-production",
				"name": "Production GA4",
				"type": "GA4",
				"enabled": true,
				"config": {"apiSecret":"secret-value","measurementId":"G-123"}
			}
		}`))
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	state, err := h.Impl.Create(ctx, &destination.DestinationResource{
		ID:                "ga4-production",
		DisplayName:       "Production GA4",
		Type:              "GA4",
		Enabled:           true,
		DefinitionVersion: 1,
		Config: map[string]any{
			"api_secret":     "secret-value",
			"measurement_id": "G-123",
		},
	})
	require.NoError(t, err)
	assert.Equal(t, &destination.DestinationState{ID: "dst-1", TransformationID: ""}, state)

	// Verify the request body carried camelCase config and the external ID.
	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(createBody), &payload))
	assert.Equal(t, map[string]any{
		"name":       "Production GA4",
		"type":       "GA4",
		"enabled":    true,
		"externalId": "ga4-production",
		"version":    float64(1),
		"config": map[string]any{
			"apiSecret":     "secret-value",
			"measurementId": "G-123",
		},
	}, payload)
}

func TestHandlerImpl_Create_ConnectsTransformation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	var (
		createCalled       bool
		connectCalled      bool
		connectDestination string
		connectTransform   string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v2/destinations":
			createCalled = true
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destination":{"id":"dst-9","name":"x","type":"WEBHOOK","enabled":true,"config":{"webhookUrl":"https://h"}}}`))

		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-9/transformation":
			connectCalled = true
			connectDestination = "dst-9"
			body, _ := io.ReadAll(r.Body)
			var p map[string]any
			_ = json.Unmarshal(body, &p)
			connectTransform, _ = p["transformationId"].(string)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destinationId":"dst-9","transformationId":"trans-1"}`))

		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	state, err := h.Impl.Create(ctx, &destination.DestinationResource{
		ID:                "webhook-1",
		DisplayName:       "x",
		Type:              "WEBHOOK",
		Enabled:           true,
		DefinitionVersion: 1,
		Transformation:    resolvedRef(resources.URN("my-transform", ttypes.TransformationResourceType), "trans-1"),
		Config:            map[string]any{"webhook_url": "https://h"},
	})
	require.NoError(t, err)
	assert.True(t, createCalled)
	assert.True(t, connectCalled)
	assert.Equal(t, "dst-9", connectDestination)
	assert.Equal(t, "trans-1", connectTransform)
	assert.Equal(t, &destination.DestinationState{ID: "dst-9", TransformationID: "trans-1"}, state)
}

func TestHandlerImpl_Update_RejectsTypeChange(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)
	c := newTestClient(t, "https://unused.example")
	h := destination.NewHandler(c, registry)

	_, err := h.Impl.Update(ctx,
		&destination.DestinationResource{ID: "x", Type: "GA4", DefinitionVersion: 1, Config: map[string]any{}},
		&destination.DestinationResource{ID: "x", Type: "WEBHOOK", DefinitionVersion: 1, Config: map[string]any{}},
		&destination.DestinationState{ID: "dst-1"},
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "type change is not supported")
}

func TestHandlerImpl_Update_ConfigChange(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	var updateBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		require.Equal(t, "/v2/destinations/dst-1", r.URL.Path)
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		updateBody = string(body)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","name":"renamed","type":"GA4","enabled":false,"config":{"apiSecret":"new-secret","measurementId":"G-999"}}}`))
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	state, err := h.Impl.Update(ctx,
		&destination.DestinationResource{
			ID:                "ga4-production",
			DisplayName:       "renamed",
			Type:              "GA4",
			Enabled:           false,
			DefinitionVersion: 1,
			Config: map[string]any{
				"api_secret":     "new-secret",
				"measurement_id": "G-999",
			},
		},
		&destination.DestinationResource{ID: "ga4-production", Type: "GA4", DefinitionVersion: 1, Config: map[string]any{}},
		&destination.DestinationState{ID: "dst-1"},
	)
	require.NoError(t, err)
	assert.Equal(t, &destination.DestinationState{ID: "dst-1", TransformationID: ""}, state)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(updateBody), &payload))
	assert.Equal(t, "renamed", payload["name"])
	assert.Equal(t, false, payload["enabled"])
	config, _ := payload["config"].(map[string]any)
	assert.Equal(t, "new-secret", config["apiSecret"])
	assert.Equal(t, "G-999", config["measurementId"])
}

func TestHandlerImpl_Update_ConnectsTransformationWhenPreviouslyNone(t *testing.T) {

	t.Run("connects transformation when previously none", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		registry := testRegistry(t)

		var (
			updateCalled  bool
			connectCalled bool
		)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1":
				updateCalled = true
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","type":"GA4","enabled":true,"config":{}}}`))

			case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1/transformation":
				connectCalled = true
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"destinationId":"dst-1","transformationId":"trans-7"}`))

			default:
				t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			}
		}))
		t.Cleanup(srv.Close)

		c := newTestClient(t, srv.URL)
		h := destination.NewHandler(c, registry)

		state, err := h.Impl.Update(ctx,
			&destination.DestinationResource{
				ID: "ga4", DisplayName: "GA4", Type: "GA4", Enabled: true, DefinitionVersion: 1,
				Transformation: resolvedRef(resources.URN("t", ttypes.TransformationResourceType), "trans-7"),
				Config:         map[string]any{},
			},
			&destination.DestinationResource{
				ID:                "ga4",
				Type:              "GA4",
				DefinitionVersion: 1,
				Config: map[string]any{
					"api_secret": "secret",
				}},
			&destination.DestinationState{ID: "dst-1", TransformationID: ""},
		)
		require.NoError(t, err)
		assert.True(t, updateCalled)
		assert.True(t, connectCalled)
		assert.Equal(t, &destination.DestinationState{ID: "dst-1", TransformationID: "trans-7"}, state)
	})

	t.Run("replaces transformation link", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		registry := testRegistry(t)

		var connectCalled bool
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1":
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","type":"GA4","enabled":true,"config":{}}}`))

			case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1/transformation":
				connectCalled = true
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"destinationId":"dst-1","transformationId":"trans-8"}`))

			default:
				t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			}
		}))
		t.Cleanup(srv.Close)

		c := newTestClient(t, srv.URL)
		h := destination.NewHandler(c, registry)

		state, err := h.Impl.Update(ctx,
			&destination.DestinationResource{
				ID:                "ga4",
				DisplayName:       "GA4",
				Type:              "GA4",
				Enabled:           true,
				DefinitionVersion: 1,
				Transformation:    resolvedRef(resources.URN("t", ttypes.TransformationResourceType), "trans-8"),
				Config:            map[string]any{},
			},
			&destination.DestinationResource{ID: "ga4", Type: "GA4", DefinitionVersion: 1, Config: map[string]any{}},
			&destination.DestinationState{ID: "dst-1", TransformationID: "trans-old"},
		)
		require.NoError(t, err)
		assert.True(t, connectCalled)
		assert.Equal(t, &destination.DestinationState{ID: "dst-1", TransformationID: "trans-8"}, state)
	})

	t.Run("disconnects transformation when removed", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		registry := testRegistry(t)

		var disconnectCalled bool
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1":
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","type":"GA4","enabled":true,"config":{}}}`))

			case r.Method == http.MethodDelete && r.URL.Path == "/v2/destinations/dst-1/transformation":
				disconnectCalled = true
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"destinationId":"dst-1","transformationId":"trans-old"}`))

			default:
				t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			}
		}))
		t.Cleanup(srv.Close)

		c := newTestClient(t, srv.URL)
		h := destination.NewHandler(c, registry)

		state, err := h.Impl.Update(ctx,
			&destination.DestinationResource{
				ID:                "ga4",
				DisplayName:       "GA4",
				Type:              "GA4",
				Enabled:           true,
				DefinitionVersion: 1,
				Transformation:    nil,
				Config:            map[string]any{},
			},
			&destination.DestinationResource{ID: "ga4", Type: "GA4", DefinitionVersion: 1, Config: map[string]any{}},
			&destination.DestinationState{ID: "dst-1", TransformationID: "trans-old"},
		)
		require.NoError(t, err)
		assert.True(t, disconnectCalled)
		assert.Equal(t, &destination.DestinationState{ID: "dst-1", TransformationID: ""}, state)
	})

	t.Run("no link change skips transformation call", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		registry := testRegistry(t)

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1":
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","type":"GA4","enabled":true,"config":{}}}`))

			default:
				t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			}
		}))
		t.Cleanup(srv.Close)

		c := newTestClient(t, srv.URL)
		h := destination.NewHandler(c, registry)

		state, err := h.Impl.Update(ctx,
			&destination.DestinationResource{
				ID:                "ga4",
				DisplayName:       "GA4",
				Type:              "GA4",
				Enabled:           true,
				DefinitionVersion: 1,
				Transformation:    resolvedRef(resources.URN("t", ttypes.TransformationResourceType), "trans-same"),
				Config:            map[string]any{},
			},
			&destination.DestinationResource{ID: "ga4", Type: "GA4", DefinitionVersion: 1, Config: map[string]any{}},
			&destination.DestinationState{ID: "dst-1", TransformationID: "trans-same"},
		)
		require.NoError(t, err)
		assert.Equal(t, &destination.DestinationState{ID: "dst-1", TransformationID: "trans-same"}, state)
	})
}

func TestHandlerImpl_Delete(t *testing.T) {

	t.Run("disconnects transformation first", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		registry := testRegistry(t)

		var (
			disconnectCalled bool
			deleteCalled     bool
		)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodDelete && r.URL.Path == "/v2/destinations/dst-1/transformation":
				disconnectCalled = true
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"destinationId":"dst-1","transformationId":"trans-old"}`))

			case r.Method == http.MethodDelete && r.URL.Path == "/v2/destinations/dst-1":
				deleteCalled = true
				w.WriteHeader(http.StatusNoContent)

			default:
				t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			}
		}))
		t.Cleanup(srv.Close)

		c := newTestClient(t, srv.URL)
		h := destination.NewHandler(c, registry)

		err := h.Impl.Delete(ctx, "ga4",
			&destination.DestinationResource{
				ID:                "ga4",
				Type:              "GA4",
				DefinitionVersion: 1,
				Config:            map[string]any{},
			},
			&destination.DestinationState{ID: "dst-1", TransformationID: "trans-old"},
		)
		require.NoError(t, err)
		assert.True(t, disconnectCalled, "transformation should be disconnected before delete")
		assert.True(t, deleteCalled)
	})

	// The backend refuses to delete a destination that still has connections, and
	// says only that. When the blocking connection is a kind this run is not
	// managing — rETL connections are behind an experimental flag — nothing in
	// the plan mentions it, so the workspace becomes un-destroyable with no hint
	// as to why. The wrapper adds the missing half.
	t.Run("explains a delete blocked by connections", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"The destination has active connections, please delete those first"}`))
		}))
		t.Cleanup(srv.Close)

		h := destination.NewHandler(newTestClient(t, srv.URL), testRegistry(t))
		err := h.Impl.Delete(context.Background(), "crm-http",
			&destination.DestinationResource{ID: "crm-http", Type: "HTTP", DefinitionVersion: 1, Config: map[string]any{}},
			&destination.DestinationState{ID: "dst-1"},
		)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "The destination has active connections",
			"the backend's own reason must survive")
		assert.Contains(t, err.Error(), "Delete them in the workspace first")
		var apiErr *client.APIError
		require.ErrorAs(t, err, &apiErr)
	})

	// Only the connections refusal earns the extra guidance; every other failure
	// is passed through, so an unrelated 400 does not acquire advice about a flag
	// that has nothing to do with it.
	t.Run("leaves an unrelated delete failure alone", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"destination is referenced by a running job"}`))
		}))
		t.Cleanup(srv.Close)

		h := destination.NewHandler(newTestClient(t, srv.URL), testRegistry(t))
		err := h.Impl.Delete(context.Background(), "crm-http",
			&destination.DestinationResource{ID: "crm-http", Type: "HTTP", DefinitionVersion: 1, Config: map[string]any{}},
			&destination.DestinationState{ID: "dst-1"},
		)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "referenced by a running job")
		assert.NotContains(t, err.Error(), "RUDDERSTACK_X_RETL_CONNECTION_SUPPORT")
	})

	t.Run("deletes destination when no transformation", func(t *testing.T) {
		t.Parallel()

		ctx := context.Background()
		registry := testRegistry(t)

		var deleteCalled bool
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodDelete && r.URL.Path == "/v2/destinations/dst-1":
				deleteCalled = true
				w.WriteHeader(http.StatusNoContent)
			default:
				t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			}
		}))
		t.Cleanup(srv.Close)

		c := newTestClient(t, srv.URL)
		h := destination.NewHandler(c, registry)

		err := h.Impl.Delete(ctx, "ga4",
			&destination.DestinationResource{
				ID:                "ga4",
				Type:              "GA4",
				DefinitionVersion: 1,
				Config:            map[string]any{},
			},
			&destination.DestinationState{ID: "dst-1", TransformationID: ""},
		)
		require.NoError(t, err)
		assert.True(t, deleteCalled)
	})
}

func TestHandlerImpl_MapRemoteToState(t *testing.T) {
	t.Parallel()

	registry := testRegistry(t)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, registry)
		resolver := urnResolver{transformationURNByID: map[string]string{
			"trans-1": resources.URN("my-transform", ttypes.TransformationResourceType),
		}}

		remote := &destination.RemoteDestination{Destination: &client.Destination{
			ID:             "dst-1",
			ExternalID:     "ga4-production",
			Name:           "Production GA4",
			Type:           "GA4",
			Version:        1,
			IsEnabled:      true,
			Config:         []byte(`{"apiSecret":"secret-value","measurementId":"G-123"}`),
			Transformation: &client.DestinationTransformationLink{ID: "trans-1"},
		}}

		resource, state, err := h.Impl.MapRemoteToState(remote, resolver)
		require.NoError(t, err)
		require.NotNil(t, resource)
		require.NotNil(t, state)

		assert.Equal(t, "ga4-production", resource.ID)
		assert.Equal(t, "Production GA4", resource.DisplayName)
		assert.Equal(t, "GA4", resource.Type)
		assert.True(t, resource.Enabled)
		assert.Equal(t, int64(1), resource.DefinitionVersion)
		require.NotNil(t, resource.Transformation)
		assert.Equal(t, resources.URN("my-transform", ttypes.TransformationResourceType), resource.Transformation.URN)
		assert.Equal(t, "id", resource.Transformation.Property)
		assert.NotNil(t, resource.Transformation.Resolve)
		assert.Equal(t, "G-123", resource.Config["measurement_id"])
		apiSecret := requireSecret(t, resource.Config, "api_secret")
		assert.True(t, apiSecret.IsUnknown(), "remote secrets must be unknown — API never returns them")
		assert.Equal(t, &destination.DestinationState{ID: "dst-1", TransformationID: "trans-1"}, state)
	})

	t.Run("no transformation", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, registry)

		remote := &destination.RemoteDestination{Destination: &client.Destination{
			ID:         "dst-2",
			ExternalID: "webhook-1",
			Name:       "Hook",
			Type:       "WEBHOOK",
			Version:    1,
			IsEnabled:  true,
			Config:     []byte(`{"webhookUrl":"https://h"}`),
		}}

		resource, state, err := h.Impl.MapRemoteToState(remote, urnResolver{})
		require.NoError(t, err)
		require.NotNil(t, resource)
		assert.Nil(t, resource.Transformation)
		assert.Equal(t, "", state.TransformationID)
	})

	t.Run("transformation not CLI managed", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, registry)

		remote := &destination.RemoteDestination{Destination: &client.Destination{
			ID:             "dst-3",
			ExternalID:     "ga4-2",
			Name:           "GA4",
			Type:           "GA4",
			Version:        1,
			Config:         []byte(`{"apiSecret":"s"}`),
			Transformation: &client.DestinationTransformationLink{ID: "ui-trans"},
		}}

		resource, state, err := h.Impl.MapRemoteToState(remote, urnResolver{}) // no URN for "ui-trans"
		require.NoError(t, err)
		// Foreign link is dropped entirely: spec ref nil and ID empty, so a later
		// unrelated Update never disconnects the user's UI-managed transformation.
		assert.Nil(t, resource.Transformation)
		assert.Equal(t, "", state.TransformationID)
	})

	t.Run("unregistered type and version errors", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, registry)

		remote := &destination.RemoteDestination{Destination: &client.Destination{
			ID:         "dst-x",
			ExternalID: "ga4-1",
			Name:       "GA4",
			Type:       "GA4",
			Version:    2, // not registered version / type
			Config:     []byte(`{}`),
		}}

		_, _, err := h.Impl.MapRemoteToState(remote, urnResolver{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unregistered type")
		assert.Contains(t, err.Error(), "RUDDERSTACK_X_UNVERIFIED_DESTINATIONS=true")
	})

	t.Run("empty external ID errors", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, registry)

		remote := &destination.RemoteDestination{Destination: &client.Destination{
			ID:     "dst-noext",
			Name:   "NoExt",
			Type:   "GA4",
			Config: []byte(`{}`),
		}}

		resource, state, err := h.Impl.MapRemoteToState(remote, urnResolver{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "empty external ID")
		assert.Nil(t, resource)
		assert.Nil(t, state)
	})
}

// TestHandlerImpl_MapRemoteToState_LegacyNativeSDK pins that state reads a
// legacy useNativeSDK as the connection_mode it means, so a managed spec
// without it plans the removal the next apply makes, and that once an apply
// has stored that mode, with the backend rewriting the pair to match, state
// reads the same connection_mode back and plans nothing.
func TestHandlerImpl_MapRemoteToState_LegacyNativeSDK(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerio.NewDefinition()))
	h := destination.NewHandler(nil, registry)

	tests := []struct {
		name   string
		config string
		want   map[string]any
	}{
		{
			name:   "legacy pair only",
			config: `{"useNativeSDK":{"web":true,"android":false}}`,
			want:   map[string]any{"connection_mode": map[string]any{"web": "device"}},
		},
		{
			name:   "after an apply that sent the derived mode",
			config: `{"connectionMode":{"web":"device"},"useNativeSDK":{"web":true},"useNativeSDKToSend":{"web":true}}`,
			want:   map[string]any{"connection_mode": map[string]any{"web": "device"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			remote := &destination.RemoteDestination{Destination: &client.Destination{
				ID: "dst-1", ExternalID: "cio", Name: "Customer.io", Type: "CUSTOMERIO", Version: 1, Config: []byte(tt.config),
			}}

			resource, _, err := h.Impl.MapRemoteToState(remote, urnResolver{})
			require.NoError(t, err)
			assert.Equal(t, tt.want, resource.Config)
		})
	}
}

// TestProvider_FormatForExport_LegacyNativeSDK pins that an exported spec
// carries the connection_mode a legacy useNativeSDK means, so the import keeps
// device mode rather than dropping it unseen.
func TestProvider_FormatForExport_LegacyNativeSDK(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerio.NewDefinition()))

	collection := resources.NewRemoteResources()
	collection.Set(destination.DestinationResourceType, map[string]*resources.RemoteResource{
		"dst-1": {ID: "dst-1", ExternalID: "cio", Data: &destination.RemoteDestination{Destination: &client.Destination{
			ID: "dst-1", Name: "Customer.io", Type: "CUSTOMERIO", Version: 1, IsEnabled: true,
			Config: []byte(`{"datacenter":"US","useNativeSDK":{"web":true,"ios":true,"android":false}}`),
		}}},
	})

	entities, _, err := destination.NewProvider(nil, registry).FormatForExport(collection, nil, stubResolver{})
	require.NoError(t, err)
	require.Len(t, entities, 1)
	spec, ok := entities[0].Content.(*specs.Spec)
	require.True(t, ok)
	assert.Equal(t, map[string]any{
		"api_key":         "{{ .CIO_API_KEY }}",
		"site_id":         "{{ .CIO_SITE_ID }}",
		"datacenter":      "US",
		"connection_mode": map[string]any{"web": "device", "ios": "device"},
	}, spec.Spec["config"])
}

func TestHandlerImpl_LoadRemoteResources(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v2/destinations", r.URL.Path)
		require.Equal(t, "true", r.URL.Query().Get("hasExternalId"))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"destinations": [
				{"id":"dst-1","externalId":"ga4-prod","name":"GA4","type":"GA4","version":1,"config":{}},
				{"id":"dst-2","name":"UI S3","type":"S3","version":1,"config":{}}
			],
			"paging": {"total": 2}
		}`))
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	// dst-2 simulates a control plane that ignores hasExternalId: it must be
	// skipped rather than fail on its unregistered type.
	remotes, err := h.Impl.LoadRemoteResources(ctx)
	require.NoError(t, err)
	require.Len(t, remotes, 1)
	assert.Equal(t, "dst-1", remotes[0].ID)
	assert.Equal(t, "ga4-prod", remotes[0].ExternalID)
}

func TestHandlerImpl_LoadRemoteResourcesErrorsOnUnregisteredManagedType(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"destinations": [
				{"id":"dst-1","externalId":"s3-1","name":"S3","type":"S3","version":1,"config":{}}
			],
			"paging": {"total": 1}
		}`))
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	_, err := h.Impl.LoadRemoteResources(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unregistered type")
	// Destinations are GA, so this now blocks applies for users who never set
	// unverifiedDestinations. The flag alone does nothing without the umbrella
	// switch, so the message has to name both or it sends them in a loop.
	assert.Contains(t, err.Error(), "RUDDERSTACK_CLI_EXPERIMENTAL=true")
	assert.Contains(t, err.Error(), "RUDDERSTACK_X_UNVERIFIED_DESTINATIONS=true")
}

func TestHandlerImpl_LoadImportableResourcesFiltersUnregisteredTypes(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.False(t, r.URL.Query().Has("hasExternalId"))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"destinations": [
				{"id":"dst-1","name":"GA4-unmanaged","type":"GA4","version":1,"config":{}},
				{"id":"dst-2","externalId":"ga4-prod","name":"GA4-managed","type":"GA4","version":1,"config":{}},
				{"id":"dst-3","name":"S3-unmanaged","type":"S3","config":{}},
				{"id":"dst-4","name":"GA4-unregistered-version","type":"GA4","version":2,"config":{}}
			],
			"paging": {"total": 4}
		}`))
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	remotes, err := h.Impl.LoadImportableResources(ctx)
	require.NoError(t, err)
	require.Len(t, remotes, 1, "only registered (type, version) pairs pass")
	assert.Equal(t, "dst-1", remotes[0].ID)
	assert.Equal(t, "", remotes[0].ExternalID)
}

// The server's hasExternalId filter is "not NULL", so a destination stored
// with externalId "" lists as managed and never as importable. No spec can own
// an empty id, so it must be offered for import like a NULL one.
func TestHandlerImpl_LoadImportableResourcesIncludesBlankExternalID(t *testing.T) {
	t.Parallel()

	var (
		blank = `{"id":"dst-blank","externalId":"","name":"GA4 blank","type":"GA4","version":1,"config":{}}`
		null  = `{"id":"dst-null","name":"GA4 null","type":"GA4","version":1,"config":{}}`
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := blank + "," + null
		switch r.URL.Query().Get("hasExternalId") {
		case "true":
			page = blank
		case "false":
			page = null
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"destinations": [` + page + `], "paging": {"total": 2}}`))
	}))
	t.Cleanup(srv.Close)

	h := destination.NewHandler(newTestClient(t, srv.URL), testRegistry(t))

	managed, err := h.Impl.LoadRemoteResources(context.Background())
	require.NoError(t, err)
	assert.Empty(t, managed)

	importable, err := h.Impl.LoadImportableResources(context.Background())
	require.NoError(t, err)
	ids := make([]string, 0, len(importable))
	for _, r := range importable {
		ids = append(ids, r.ID)
	}
	assert.Equal(t, []string{"dst-blank", "dst-null"}, ids)
}

// Destinations created before definitions were versioned report no version,
// which the control plane resolves to major 1. Read as version 0 they match no
// registered definition: import would skip them and a managed one would fail
// every apply.
func TestHandlerImpl_NullVersionResolvesToDefinitionVersion1(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"destinations": [
				{"id":"dst-null","name":"CIO null","type":"CUSTOMERIO","version":null,"config":{"siteID":"site","apiKey":"key","datacenter":"US"}},
				{"id":"dst-absent","name":"CIO absent","type":"CUSTOMERIO","config":{"siteID":"site","apiKey":"key","datacenter":"US"}}
			],
			"paging": {"total": 2}
		}`))
	}))
	t.Cleanup(srv.Close)

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerio.NewDefinition()))
	h := destination.NewHandler(newTestClient(t, srv.URL), registry)

	importable, err := h.Impl.LoadImportableResources(context.Background())
	require.NoError(t, err)
	versions := make(map[string]int64, len(importable))
	for _, r := range importable {
		versions[r.ID] = r.Version
	}
	assert.Equal(t, map[string]int64{"dst-null": 1, "dst-absent": 1}, versions)
}

// --- Import ---

// callTracker records the order of API calls a mock server receives, so tests
// can assert on ordering invariants (e.g. SetExternalID must run after Update).
type callTracker struct {
	calls []string
}

func (c *callTracker) record(name string) {
	c.calls = append(c.calls, name)
}

func TestHandlerImpl_Import_ReplacesLinkAndSetsExternalIDAfterUpdate(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)
	tracker := &callTracker{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v2/destinations/dst-1":
			tracker.record("get")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","name":"GA4","type":"GA4","version":1,"enabled":true,"config":{"apiSecret":"old","measurementId":"G-1"}}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v2/destinations/dst-1/transformation":
			tracker.record("get-transformation")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destinationId":"dst-1","transformationId":"trans-old"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1":
			tracker.record("update")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","type":"GA4","version":1,"enabled":true,"config":{}}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1/transformation":
			tracker.record("connect-transformation")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destinationId":"dst-1","transformationId":"trans-new"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1/external-id":
			tracker.record("set-external-id")
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	state, err := h.Impl.Import(ctx, &destination.DestinationResource{
		ID: "ga4-production", DisplayName: "Production GA4", Type: "GA4", Enabled: true, DefinitionVersion: 1,
		Transformation: resolvedRef(resources.URN("t", ttypes.TransformationResourceType), "trans-new"),
		Config:         map[string]any{"api_secret": "new-secret", "measurement_id": "G-2"},
	}, "dst-1")
	require.NoError(t, err)
	assert.Equal(t, &destination.DestinationState{ID: "dst-1", TransformationID: "trans-new"}, state)
	assert.Equal(t,
		[]string{"get", "get-transformation", "update", "connect-transformation", "set-external-id"},
		tracker.calls,
		"SetExternalID must run after Update reconciles config and the transformation link",
	)
}

func TestHandlerImpl_Import_DisconnectsTransformationWhenSpecHasNone(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	var disconnectCalled bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v2/destinations/dst-1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","name":"WH","type":"WEBHOOK","version":1,"enabled":true,"config":{"webhookUrl":"https://h"}}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v2/destinations/dst-1/transformation":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destinationId":"dst-1","transformationId":"trans-old"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","type":"WEBHOOK","version":1,"enabled":true,"config":{}}}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v2/destinations/dst-1/transformation":
			disconnectCalled = true
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destinationId":"dst-1","transformationId":"trans-old"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1/external-id":
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	state, err := h.Impl.Import(ctx, &destination.DestinationResource{
		ID: "webhook-1", DisplayName: "WH", Type: "WEBHOOK", Enabled: true, DefinitionVersion: 1,
		Config: map[string]any{"webhook_url": "https://h"},
	}, "dst-1")
	require.NoError(t, err)
	assert.True(t, disconnectCalled)
	assert.Equal(t, &destination.DestinationState{ID: "dst-1", TransformationID: ""}, state)
}

func TestHandlerImpl_Import_NoLinkChangeSkipsTransformationCall(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v2/destinations/dst-1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","name":"WH","type":"WEBHOOK","version":1,"enabled":true,"config":{"webhookUrl":"https://h"}}}`))

		case r.Method == http.MethodGet && r.URL.Path == "/v2/destinations/dst-1/transformation":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destinationId":"dst-1","transformationId":"trans-same"}`))

		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","type":"WEBHOOK","version":1,"enabled":true,"config":{}}}`))

		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1/external-id":
			w.WriteHeader(http.StatusOK)

		default:
			t.Errorf("unexpected request: %s %s (transformation link should be a no-op)", r.Method, r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	state, err := h.Impl.Import(ctx, &destination.DestinationResource{
		ID: "webhook-1", DisplayName: "WH", Type: "WEBHOOK", Enabled: true, DefinitionVersion: 1,
		Transformation: resolvedRef(resources.URN("t", ttypes.TransformationResourceType), "trans-same"),
		Config:         map[string]any{"webhook_url": "https://h"},
	}, "dst-1")
	require.NoError(t, err)
	assert.Equal(t, &destination.DestinationState{ID: "dst-1", TransformationID: "trans-same"}, state)
}

func TestHandlerImpl_Import_GetErrorPropagates(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"message":"boom"}`))
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	_, err := h.Impl.Import(ctx, &destination.DestinationResource{ID: "x", Type: "WEBHOOK", DefinitionVersion: 1, Config: map[string]any{}}, "dst-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "getting destination during import")
}

func TestHandlerImpl_Import_UpdateErrorSkipsSetExternalID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	var setExternalIDCalled bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v2/destinations/dst-1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","name":"WH","type":"WEBHOOK","version":1,"enabled":true,"config":{"webhookUrl":"https://some-dummy-url.com"}}}`))

		case r.Method == http.MethodGet && r.URL.Path == "/v2/destinations/dst-1/transformation":
			w.WriteHeader(http.StatusInternalServerError)

		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"unable to complete the request"}`))

		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1/external-id":
			setExternalIDCalled = true
			w.WriteHeader(http.StatusOK)

		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	_, err := h.Impl.Import(ctx, &destination.DestinationResource{
		ID:                "webhook-1",
		Type:              "WEBHOOK",
		DefinitionVersion: 1,
		Config:            map[string]any{"webhook_url": "https://some-dummy-url.com"},
	}, "dst-1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "getting transformation during import")
	assert.False(t, setExternalIDCalled, "external ID must not be set when Update fails")
}

func TestHandlerImpl_Import_TransformatioNotFoundSetsEmptyTransformationID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	var setExternalIDCalled bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v2/destinations/dst-1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destination":{"id":"dst-1","name":"WH","type":"WEBHOOK", "version":1, "enabled":true,"config":{"webhookUrl":"https://some-dummy-url.com"}}}`))

		case r.Method == http.MethodGet && r.URL.Path == "/v2/destinations/dst-1/transformation":
			w.WriteHeader(http.StatusNotFound)

		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"message":"ok"}`))

		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-1/external-id":
			setExternalIDCalled = true
			w.WriteHeader(http.StatusOK)

		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	state, err := h.Impl.Import(ctx, &destination.DestinationResource{
		ID:                "webhook-1",
		Type:              "WEBHOOK",
		DefinitionVersion: 1,
		Config:            map[string]any{"webhook_url": "https://some-dummy-url.com"},
	}, "dst-1")

	require.NoError(t, err)
	assert.True(t, setExternalIDCalled)
	assert.Equal(t, &destination.DestinationState{ID: "dst-1", TransformationID: ""}, state)
}

// stubResolver is a minimal resolver.ReferenceResolver for FormatForExport tests.
type stubResolver struct {
	fn func(entityType, remoteID string) (string, error)
}

func (r stubResolver) ResolveToReference(entityType string, remoteID string) (string, error) {
	return r.fn(entityType, remoteID)
}

func TestHandlerImpl_FormatForExport(t *testing.T) {
	registry := testRegistry(t)

	t.Run("empty collection", func(t *testing.T) {

		h := destination.NewHandler(nil, registry)

		entities, entries, err := h.Impl.FormatForExport(map[string]*destination.RemoteDestination{}, nil, nil)
		require.NoError(t, err)
		assert.Nil(t, entities)
		assert.Nil(t, entries)
	})

	t.Run("basic spec without secrets or transformation", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, registry)

		collection := map[string]*destination.RemoteDestination{
			"webhook-1": {Destination: &client.Destination{
				ID:          "dst-1",
				WorkspaceID: "ws-1",
				Name:        "My Webhook",
				Type:        "WEBHOOK",
				Version:     1,
				IsEnabled:   true,
				Config:      []byte(`{"webhookUrl":"https://example.com/hook"}`),
			}},
		}

		entities, entries, err := h.Impl.FormatForExport(collection, nil, stubResolver{})
		require.NoError(t, err)
		require.Len(t, entities, 1)
		require.Len(t, entries, 1)

		assert.Equal(t, importmanifest.ImportEntry{
			WorkspaceID: "ws-1",
			URN:         resources.URN("webhook-1", destination.DestinationResourceType),
			RemoteID:    "dst-1",
		}, entries[0])

		assert.Equal(t, filepath.Join("destinations", "webhook-1.yaml"), entities[0].RelativePath)

		spec, ok := entities[0].Content.(*specs.Spec)
		require.True(t, ok)
		assert.Equal(t, specs.SpecVersionV1, spec.Version)
		assert.Equal(t, destination.DestinationSpecKind, spec.Kind)
		assert.Equal(t, map[string]any{
			"id":                 "webhook-1",
			"display_name":       "My Webhook",
			"type":               "WEBHOOK",
			"enabled":            true,
			"definition_version": int64(1),
			"config": map[string]any{
				"webhook_url": "https://example.com/hook",
			},
		}, spec.Spec)
		assert.Equal(t, destination.DestinationMetadataName, spec.Metadata["name"])
	})

	t.Run("masks secret keys with external ID prefix", func(t *testing.T) {
		h := destination.NewHandler(nil, registry)

		collection := map[string]*destination.RemoteDestination{
			"ga4-production": {Destination: &client.Destination{
				ID:        "dst-2",
				Name:      "GA4",
				Type:      "GA4",
				Version:   1,
				IsEnabled: true,
				Config:    []byte(`{"apiSecret":"super-secret","measurementId":"G-123"}`),
			}},
		}

		entities, _, err := h.Impl.FormatForExport(collection, nil, stubResolver{})
		require.NoError(t, err)
		require.Len(t, entities, 1)

		spec, ok := entities[0].Content.(*specs.Spec)
		require.True(t, ok)
		config, ok := spec.Spec["config"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "{{ .GA4_PRODUCTION_API_SECRET }}", config["api_secret"], "hyphens in the external ID become underscores")
		assert.Equal(t, "G-123", config["measurement_id"], "non-secret keys are left untouched")
	})

	t.Run("writes a reference for a required secret the API omits", func(t *testing.T) {
		h := destination.NewHandler(nil, registry)

		collection := map[string]*destination.RemoteDestination{
			"ga4-production": {Destination: &client.Destination{
				ID:        "dst-2",
				Name:      "GA4",
				Type:      "GA4",
				Version:   1,
				IsEnabled: true,
				// The API strips this secret from every response. The test
				// definition requires api_secret, so export scaffolds a reference
				// for it; an optional one stays out (see
				// TestHandlerImpl_FormatForExport_RequiredSecretsTheAPIStrips).
				Config: []byte(`{"measurementId":"G-123"}`),
			}},
		}

		entities, _, err := h.Impl.FormatForExport(collection, nil, stubResolver{})
		require.NoError(t, err)
		require.Len(t, entities, 1)

		spec, ok := entities[0].Content.(*specs.Spec)
		require.True(t, ok)
		config, ok := spec.Spec["config"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "{{ .GA4_PRODUCTION_API_SECRET }}", config["api_secret"])
		assert.Equal(t, "G-123", config["measurement_id"])
	})

	t.Run("prunes empty secret keys instead of masking them", func(t *testing.T) {
		h := destination.NewHandler(nil, registry)

		collection := map[string]*destination.RemoteDestination{
			"ga4-production": {Destination: &client.Destination{
				ID:        "dst-2",
				Name:      "GA4",
				Type:      "GA4",
				Version:   1,
				IsEnabled: true,
				// An unset secret is stored as "" rather than pruned by the API,
				// so it reaches export and must not become a var placeholder.
				Config: []byte(`{"apiSecret":"","measurementId":"G-123"}`),
			}},
		}

		entities, _, err := h.Impl.FormatForExport(collection, nil, stubResolver{})
		require.NoError(t, err)
		require.Len(t, entities, 1)

		spec, ok := entities[0].Content.(*specs.Spec)
		require.True(t, ok)
		config, ok := spec.Spec["config"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, map[string]any{
			"measurement_id": "G-123",
		}, config, "an empty secret gives the user nothing to fill in")
	})

	t.Run("prunes null secret keys instead of masking them", func(t *testing.T) {
		h := destination.NewHandler(nil, registry)

		collection := map[string]*destination.RemoteDestination{
			"ga4-production": {Destination: &client.Destination{
				ID:        "dst-2",
				Name:      "GA4",
				Type:      "GA4",
				Version:   1,
				IsEnabled: true,
				Config:    []byte(`{"apiSecret":null,"measurementId":"G-123"}`),
			}},
		}

		entities, _, err := h.Impl.FormatForExport(collection, nil, stubResolver{})
		require.NoError(t, err)
		require.Len(t, entities, 1)

		spec, ok := entities[0].Content.(*specs.Spec)
		require.True(t, ok)
		config, ok := spec.Spec["config"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, map[string]any{
			"measurement_id": "G-123",
		}, config)
	})

	t.Run("prunes empty strings, nulls, arrays and objects", func(t *testing.T) {
		h := destination.NewHandler(nil, registry)

		collection := map[string]*destination.RemoteDestination{
			"ga4-production": {Destination: &client.Destination{
				ID:        "dst-2",
				Name:      "GA4",
				Type:      "GA4",
				Version:   1,
				IsEnabled: true,
				Config:    []byte(`{"apiSecret":"","measurementId":null,"debugMode":false,"blacklistedEvents":[],"advancedOptions":{}}`),
			}},
		}

		entities, _, err := h.Impl.FormatForExport(collection, nil, stubResolver{})
		require.NoError(t, err)
		require.Len(t, entities, 1)

		spec, ok := entities[0].Content.(*specs.Spec)
		require.True(t, ok)
		config, ok := spec.Spec["config"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, map[string]any{
			"debug_mode": false,
		}, config, "false is a meaningful setting, not absence")
	})

	t.Run("prunes containers holding only empty members", func(t *testing.T) {
		h := destination.NewHandler(nil, registry)

		collection := map[string]*destination.RemoteDestination{
			"ga4-production": {Destination: &client.Destination{
				ID:        "dst-2",
				Name:      "GA4",
				Type:      "GA4",
				Version:   1,
				IsEnabled: true,
				Config: []byte(`{
					"apiSecret": "",
					"measurementId": "G-123",
					"blacklistedEvents": [{"eventName": ""}, {"eventName": null}],
					"advancedOptions": {"provider": "", "categories": [], "overrides": {"enabledFor": null}}
				}`),
			}},
		}

		entities, _, err := h.Impl.FormatForExport(collection, nil, stubResolver{})
		require.NoError(t, err)
		require.Len(t, entities, 1)

		spec, ok := entities[0].Content.(*specs.Spec)
		require.True(t, ok)
		config, ok := spec.Spec["config"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, map[string]any{
			"measurement_id": "G-123",
		}, config, "a container whose every member is empty is itself empty")
	})

	t.Run("keeps containers holding any populated member", func(t *testing.T) {
		h := destination.NewHandler(nil, registry)

		collection := map[string]*destination.RemoteDestination{
			"ga4-production": {Destination: &client.Destination{
				ID:        "dst-2",
				Name:      "GA4",
				Type:      "GA4",
				Version:   1,
				IsEnabled: true,
				Config:    []byte(`{"apiSecret":"","blacklistedEvents":[{"eventName":""},{"eventName":"Order Completed"}]}`),
			}},
		}

		entities, _, err := h.Impl.FormatForExport(collection, nil, stubResolver{})
		require.NoError(t, err)
		require.Len(t, entities, 1)

		spec, ok := entities[0].Content.(*specs.Spec)
		require.True(t, ok)
		config, ok := spec.Spec["config"].(map[string]any)
		require.True(t, ok)
		assert.Equal(t, map[string]any{
			"blacklisted_events": []any{"", "Order Completed"},
		}, config, "emptiness is a property of the whole value, not of each member")
	})

	// The managed-transformation case, with the real ImportRefResolver and the
	// export/load round trip, is in export_ref_test.go.
	t.Run("resolves transformation reference", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, registry)

		collection := map[string]*destination.RemoteDestination{
			"ga4-production": {Destination: &client.Destination{
				ID:             "dst-2",
				Name:           "GA4",
				Type:           "GA4",
				Version:        1,
				Config:         []byte(`{"apiSecret":"s","measurementId":"G-1"}`),
				Transformation: &client.DestinationTransformationLink{ID: "trans-1"},
			}},
		}

		resolver := stubResolver{fn: func(entityType, remoteID string) (string, error) {
			assert.Equal(t, ttypes.TransformationResourceType, entityType)
			assert.Equal(t, "trans-1", remoteID)
			return "#transformation:my-transform", nil
		}}

		entities, _, err := h.Impl.FormatForExport(collection, nil, resolver)
		require.NoError(t, err)
		require.Len(t, entities, 1)

		spec, ok := entities[0].Content.(*specs.Spec)
		require.True(t, ok)
		assert.Equal(t, "#transformation:my-transform", spec.Spec["transformation"])
	})

	t.Run("transformation resolution error fails export", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, registry)

		collection := map[string]*destination.RemoteDestination{
			"ga4-production": {Destination: &client.Destination{
				ID:             "dst-2",
				Name:           "GA4",
				Type:           "GA4",
				Version:        1,
				Config:         []byte(`{"apiSecret":"s","measurementId":"G-1"}`),
				Transformation: &client.DestinationTransformationLink{ID: "trans-foreign"},
			}},
		}

		resolver := stubResolver{fn: func(string, string) (string, error) {
			return "", fmt.Errorf("resource not present in resources collection")
		}}

		entities, entries, err := h.Impl.FormatForExport(collection, nil, resolver)
		require.Error(t, err, "an unresolved transformation link must fail the export, not fall back to a raw ID")
		assert.Nil(t, entities)
		assert.Nil(t, entries)
	})

	t.Run("unregistered type version errors", func(t *testing.T) {
		t.Parallel()

		h := destination.NewHandler(nil, registry)

		collection := map[string]*destination.RemoteDestination{
			"s3-1": {Destination: &client.Destination{
				ID:     "dst-3",
				Name:   "S3",
				Type:   "S3",
				Config: []byte(`{}`),
			}},
		}

		_, _, err := h.Impl.FormatForExport(collection, nil, stubResolver{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "getting destination definition")
	})
}

func s3TestRegistry(t *testing.T) *definitions.Registry {
	t.Helper()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(s3.NewDefinition()))
	return registry
}

func TestHandlerImpl_Create_SendsAPIType(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := s3TestRegistry(t)

	var createBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		createBody = string(body)

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"destination": {
				"id": "dst-s3",
				"externalId": "my-s3",
				"name": "My S3",
				"type": "S3",
				"version": 1,
				"enabled": true,
				"config": {"bucketName":"my-bucket"}
			}
		}`))
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	_, err := h.Impl.Create(ctx, &destination.DestinationResource{
		ID:                "my-s3",
		DisplayName:       "My S3",
		Type:              "s3",
		Enabled:           true,
		DefinitionVersion: 1,
		Config:            map[string]any{"bucket_name": "my-bucket"},
	})
	require.NoError(t, err)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(createBody), &payload))
	assert.Equal(t, "S3", payload["type"], "Create must send upstream APIType, not local type")
}

func TestHandlerImpl_MapRemoteToState_EmitsLocalType(t *testing.T) {
	t.Parallel()

	registry := s3TestRegistry(t)
	h := destination.NewHandler(nil, registry)

	remote := &destination.RemoteDestination{Destination: &client.Destination{
		ID:         "dst-s3",
		ExternalID: "my-s3",
		Name:       "My S3",
		Type:       "S3",
		Version:    1,
		IsEnabled:  true,
		Config:     []byte(`{"bucketName":"my-bucket"}`),
	}}

	resource, _, err := h.Impl.MapRemoteToState(remote, urnResolver{})
	require.NoError(t, err)
	assert.Equal(t, "s3", resource.Type)
	assert.Equal(t, "my-bucket", resource.Config["bucket_name"])
	assert.NotContains(t, resource.Config, "access_key", "absent secrets are not invented")
	assert.NotContains(t, resource.Config, "access_key_id", "absent secrets are not invented")
}

func TestHandlerImpl_Import_TranslatesAPITypeToLocal(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := s3TestRegistry(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v2/destinations/dst-s3":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destination":{"id":"dst-s3","name":"My S3","type":"S3","version":1,"enabled":true,"config":{"bucketName":"old-bucket"}}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v2/destinations/dst-s3/transformation":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destinationId":"dst-s3","transformationId":""}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-s3":
			body, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			var payload map[string]any
			require.NoError(t, json.Unmarshal(body, &payload))
			assert.Equal(t, "S3", payload["type"], "Update must send APIType")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"destination":{"id":"dst-s3","type":"S3","version":1,"enabled":true,"config":{"bucketName":"my-bucket"}}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v2/destinations/dst-s3/external-id":
			w.WriteHeader(http.StatusOK)
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	// Spec uses local type "s3"; remote returns API type "S3". Import must
	// translate before Update's immutable-type check.
	state, err := h.Impl.Import(ctx, &destination.DestinationResource{
		ID:                "my-s3",
		DisplayName:       "My S3",
		Type:              "s3",
		Enabled:           true,
		DefinitionVersion: 1,
		Config:            map[string]any{"bucket_name": "my-bucket"},
	}, "dst-s3")
	require.NoError(t, err)
	assert.Equal(t, &destination.DestinationState{ID: "dst-s3", TransformationID: ""}, state)
}

// Dropping the unselected member can leave the selected one as the block's only
// key. When that selected list is deliberately empty — whitelisting with no
// events named, which discards everything — pruning would delete the block,
// while MapRemoteToState keeps it: import would hand back a spec that diffs
// against the state it was generated from, and applying it would erase the
// setting upstream.
func TestHandlerImpl_FormatForExport_KeepsEmptySelectedEventFilter(t *testing.T) {
	t.Parallel()

	registry := testRegistry(t)

	tests := []struct {
		name   string
		config string
		want   any
	}{
		{
			name:   "empty selected list survives pruning",
			config: `{"trackingID":"UA-1","eventFilteringOption":"whitelistedEvents","whitelistedEvents":[{"eventName":""}],"blacklistedEvents":[{"eventName":"B"}]}`,
			want:   map[string]any{"whitelist": []any{""}},
		},
		{
			name:   "cleared unselected list never reaches the spec",
			config: `{"trackingID":"UA-1","eventFilteringOption":"whitelistedEvents","whitelistedEvents":[{"eventName":"Order Completed"}],"blacklistedEvents":[{"eventName":""}]}`,
			want:   map[string]any{"whitelist": []any{"Order Completed"}},
		},
		{
			name:   "filtering switched off leaves no block behind",
			config: `{"trackingID":"UA-1","eventFilteringOption":"disable","whitelistedEvents":[{"eventName":""}],"blacklistedEvents":[{"eventName":""}]}`,
			want:   nil,
		},
		{
			// No discriminator means upstream applies no filtering, so a cleared
			// list carries no setting to protect. Emitting it would hand back a
			// spec whose next apply supplies the missing discriminator and turns
			// filtering on — flipping the destination to discard every event.
			name:   "cleared list with no discriminator is not protected",
			config: `{"trackingID":"UA-1","whitelistedEvents":[{"eventName":""}]}`,
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := destination.NewHandler(nil, registry)
			entities, _, err := h.Impl.FormatForExport(map[string]*destination.RemoteDestination{
				"filtered-1": {Destination: &client.Destination{
					ID:        "dst-f1",
					Name:      "Filtered",
					Type:      "FILTERED",
					Version:   1,
					IsEnabled: true,
					Config:    []byte(tt.config),
				}},
			}, nil, stubResolver{})
			require.NoError(t, err)
			require.Len(t, entities, 1)

			spec, ok := entities[0].Content.(*specs.Spec)
			require.True(t, ok)
			config, ok := spec.Spec["config"].(map[string]any)
			require.True(t, ok)

			if tt.want == nil {
				assert.NotContains(t, config, "event_filtering")
				return
			}
			assert.Equal(t, tt.want, config["event_filtering"])
		})
	}
}

func TestHandlerImpl_FormatForExport_EmitsLocalType(t *testing.T) {
	registry := s3TestRegistry(t)
	h := destination.NewHandler(nil, registry)

	collection := map[string]*destination.RemoteDestination{
		"my-s3": {Destination: &client.Destination{
			ID:          "dst-s3",
			WorkspaceID: "ws-1",
			Name:        "My S3",
			Type:        "S3",
			Version:     1,
			IsEnabled:   true,
			Config:      []byte(`{"bucketName":"my-bucket","accessKey":"secret"}`),
		}},
	}

	entities, _, err := h.Impl.FormatForExport(collection, nil, stubResolver{})
	require.NoError(t, err)
	require.Len(t, entities, 1)

	spec, ok := entities[0].Content.(*specs.Spec)
	require.True(t, ok)
	assert.Equal(t, "s3", spec.Spec["type"])
	config, ok := spec.Spec["config"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "my-bucket", config["bucket_name"])
	assert.Equal(t, "{{ .MY_S3_ACCESS_KEY }}", config["access_key"])
	assert.NotContains(t, config, "access_key_id", "absent secrets are not invented")
}

func TestHandlerImpl_SecretOnlyDiff(t *testing.T) {
	t.Parallel()

	registry := testRegistry(t)
	h := destination.NewHandler(nil, registry)

	local, err := h.Impl.ExtractResourcesFromSpec("x", &destination.DestinationSpec{
		ID:                "ga4",
		DisplayName:       "GA4",
		Type:              "GA4",
		Enabled:           true,
		DefinitionVersion: lo.ToPtr[int64](1),
		Config: map[string]any{
			"api_secret":     "local-secret",
			"measurement_id": "G-123",
		},
	})
	require.NoError(t, err)

	remote := &destination.RemoteDestination{Destination: &client.Destination{
		ID:         "dst-1",
		ExternalID: "ga4",
		Name:       "GA4",
		Type:       "GA4",
		Version:    1,
		IsEnabled:  true,
		// API omits the secret; measurement_id matches local.
		Config: []byte(`{"measurementId":"G-123"}`),
	}}
	remoteMapped, _, err := h.Impl.MapRemoteToState(remote, urnResolver{})
	require.NoError(t, err)

	propertyDiffs, secretOnly := differ.CompareData(
		resources.ResourceData{
			"id":                 remoteMapped.ID,
			"display_name":       remoteMapped.DisplayName,
			"type":               remoteMapped.Type,
			"enabled":            remoteMapped.Enabled,
			"definition_version": remoteMapped.DefinitionVersion,
			"config":             remoteMapped.Config,
		},
		resources.ResourceData{
			"id":                 local["ga4"].ID,
			"display_name":       local["ga4"].DisplayName,
			"type":               local["ga4"].Type,
			"enabled":            local["ga4"].Enabled,
			"definition_version": local["ga4"].DefinitionVersion,
			"config":             local["ga4"].Config,
		},
	)
	require.NotEmpty(t, propertyDiffs, "unknown remote secret must differ from known local secret")
	assert.True(t, secretOnly, "phantom secret drift must be classified as secret-only")
}

func TestHandlerImpl_Create_RevealsWrappedSecrets(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	var createBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		createBody = string(body)

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"destination": {
				"id": "dst-1",
				"externalId": "ga4-production",
				"name": "Production GA4",
				"type": "GA4",
				"enabled": true,
				"config": {"apiSecret":"secret-value","measurementId":"G-123"}
			}
		}`))
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	extracted, err := h.Impl.ExtractResourcesFromSpec("x", &destination.DestinationSpec{
		ID:                "ga4-production",
		DisplayName:       "Production GA4",
		Type:              "GA4",
		Enabled:           true,
		DefinitionVersion: lo.ToPtr[int64](1),
		Config: map[string]any{
			"api_secret":     "secret-value",
			"measurement_id": "G-123",
		},
	})
	require.NoError(t, err)

	_, err = h.Impl.Create(ctx, extracted["ga4-production"])
	require.NoError(t, err)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(createBody), &payload))
	config, ok := payload["config"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "secret-value", config["apiSecret"], "API payload must carry the revealed secret, not a mask")
	assert.Equal(t, "G-123", config["measurementId"])
	assert.NotContains(t, createBody, "(unknown)")
	assert.NotContains(t, createBody, "***")
}
