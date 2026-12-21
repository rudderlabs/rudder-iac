package destination_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/zendesk"
	ttypes "github.com/rudderlabs/rudder-iac/cli/internal/providers/transformations/types"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A local HTTP server exercises the same create/update/readback conversion paths
// as apply without requiring a live OAuth account or mutating a workspace.
func TestHandlerImpl_ZendeskV2CreateUpdateRoundTrip(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(zendesk.NewDefinition()))
	require.NoError(t, registry.Register(zendesk.NewDefinitionV2()))

	var (
		requests []client.Destination
		stored   client.Destination
		seenGet  bool
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			seenGet = true
			assert.Equal(t, "/v2/destinations/dst-zendesk", r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"destination": stored}))
			return
		}
		if r.Method == http.MethodPost {
			assert.Equal(t, "/v2/destinations", r.URL.Path)
		} else {
			assert.Equal(t, http.MethodPut, r.Method)
			assert.Equal(t, "/v2/destinations/dst-zendesk", r.URL.Path)
		}
		var payload client.Destination
		require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		requests = append(requests, payload)
		stored = payload
		stored.ID = "dst-zendesk"
		stored.ExternalID = "zendesk-prod"
		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(map[string]any{"destination": stored}))
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)
	spec := &destination.DestinationSpec{
		ID: "zendesk-prod", DisplayName: "Zendesk Production", Type: "zendesk", Enabled: true,
		DefinitionVersion: lo.ToPtr[int64](2),
		Config: map[string]any{
			"rudder_account_id": "oauth-zendesk-account",
			"source_name":       "Acme Web",
			"connection_mode":   map[string]any{"web": "cloud"},
		},
	}
	extracted, err := h.Impl.ExtractResourcesFromSpec("zendesk.yaml", spec)
	require.NoError(t, err)
	created := extracted[spec.ID]
	state, err := h.Impl.Create(t.Context(), created)
	require.NoError(t, err)
	assert.Equal(t, "dst-zendesk", state.ID)

	updatedSpec := *spec
	updatedSpec.DisplayName = "Zendesk Updated"
	updatedSpec.Config = map[string]any{
		"rudder_account_id":     "oauth-zendesk-account",
		"source_name":           "Updated Web",
		"search_by_external_id": true,
		"connection_mode":       map[string]any{"web": "cloud"},
	}
	updated, err := h.Impl.ExtractResourcesFromSpec("zendesk.yaml", &updatedSpec)
	require.NoError(t, err)
	newState, err := h.Impl.Update(t.Context(), updated[spec.ID], created, state)
	require.NoError(t, err)
	assert.Equal(t, state, newState)

	require.Len(t, requests, 2)
	for _, request := range requests {
		assert.Equal(t, "ZENDESK", request.Type)
		assert.Equal(t, int64(2), request.Version)
		var config map[string]any
		require.NoError(t, json.Unmarshal(request.Config, &config))
		assert.Equal(t, "oauth-zendesk-account", config["rudderAccountId"])
		assert.NotContains(t, config, "email")
		assert.NotContains(t, config, "apiToken")
		assert.NotContains(t, config, "domain")
	}
	var createConfig, updateConfig map[string]any
	require.NoError(t, json.Unmarshal(requests[0].Config, &createConfig))
	require.NoError(t, json.Unmarshal(requests[1].Config, &updateConfig))
	assert.Equal(t, map[string]any{
		"rudderAccountId":             "oauth-zendesk-account",
		"sourceName":                  "Acme Web",
		"createUsersAsVerified":       false,
		"sendGroupCallsWithoutUserId": false,
		"removeUsersFromOrganization": false,
		"searchByExternalId":          false,
		"connectionMode":              map[string]any{"web": "cloud"},
	}, createConfig)
	assert.Equal(t, "Zendesk Updated", requests[1].Name)
	assert.Equal(t, "Updated Web", updateConfig["sourceName"])
	assert.Equal(t, true, updateConfig["searchByExternalId"])
	assert.Equal(t, "ZENDESK", stored.Type)

	readBack, err := c.Destinations.Get(t.Context(), "dst-zendesk")
	require.NoError(t, err)
	assert.True(t, seenGet)
	remote, remoteState, err := h.Impl.MapRemoteToState(
		&destination.RemoteDestination{Destination: readBack}, urnResolver{},
	)
	require.NoError(t, err)
	assert.Equal(t, updated[spec.ID], remote)
	assert.Equal(t, newState, remoteState)

	v1, err := registry.GetByAPIType("ZENDESK", 1)
	require.NoError(t, err)
	assert.Equal(t, []string{"api_token", "email"}, v1.SecretKeys())
	v1Errors := v1.ValidateConfig(map[string]any{
		"api_token": "token", "email": "admin@example.com", "domain": "acme",
		"rudder_account_id": "account",
	})
	require.Len(t, v1Errors, 1)
	assert.Equal(t, "/rudder_account_id", v1Errors[0].Path)
	assert.Contains(t, v1Errors[0].Message, "unknown")
	assert.Empty(t, v1.ValidateConfig(map[string]any{
		"api_token": "token", "email": "admin@example.com", "domain": "acme",
	}))
}

// TestHandlerImpl_GA4RoundTrip exercises the full happy path against the real
// registry converter: spec → extract → Create (camelCase payload) → remote
// response → MapRemoteToState (snake_case round-trip). It asserts the config
// survives a snake_case → camelCase → snake_case round-trip unchanged, which is
// the correctness invariant the differ relies on.
func TestHandlerImpl_GA4RoundTrip(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	registry := testRegistry(t)

	localConfig := map[string]any{
		"api_secret":     "secret-value",
		"measurement_id": "G-123",
	}
	// The camelCase form we expect the API to receive and echo back.
	apiConfigJSON := `{"apiSecret":"secret-value","measurementId":"G-123"}`

	var createBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "/v2/destinations", r.URL.Path)

		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		createBody = string(body)

		// Echo back the config the API received, plus server-assigned IDs.
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"destination": {
				"id": "dst-ga4",
				"externalId": "ga4-production",
				"name": "Production GA4",
				"type": "GA4",
				"enabled": true,
				"config": ` + apiConfigJSON + `
			}
		}`))
	}))
	t.Cleanup(srv.Close)

	c := newTestClient(t, srv.URL)
	h := destination.NewHandler(c, registry)

	// 1. Spec → resource (ExtractResourcesFromSpec)
	spec := &destination.DestinationSpec{
		ID:                "ga4-production",
		DisplayName:       "Production GA4",
		Type:              "GA4",
		Enabled:           true,
		DefinitionVersion: lo.ToPtr[int64](1),
		Config:            localConfig,
	}
	extracted, err := h.Impl.ExtractResourcesFromSpec("destinations/ga4.yaml", spec)
	require.NoError(t, err)
	resource := extracted["ga4-production"]
	require.NotNil(t, resource)
	assert.Equal(t, "G-123", resource.Config["measurement_id"])
	apiSecret := requireSecret(t, resource.Config, "api_secret")
	assert.Equal(t, "secret-value", apiSecret.Reveal())

	// 2. Create — verify camelCase payload
	state, err := h.Impl.Create(ctx, resource)
	require.NoError(t, err)
	assert.Equal(t, "dst-ga4", state.ID)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(createBody), &payload))
	configPayload, _ := payload["config"].(map[string]any)
	assert.Equal(t, "secret-value", configPayload["apiSecret"])
	assert.Equal(t, "G-123", configPayload["measurementId"])

	// 3. Remote response → state (MapRemoteToState) — verify snake_case round-trip
	remote := &destination.RemoteDestination{Destination: &client.Destination{
		ID:         state.ID,
		ExternalID: "ga4-production",
		Name:       "Production GA4",
		Type:       "GA4",
		Version:    1,
		IsEnabled:  true,
		Config:     []byte(apiConfigJSON),
	}}

	roundTripped, _, err := h.Impl.MapRemoteToState(remote, urnResolver{})
	require.NoError(t, err)
	require.NotNil(t, roundTripped)

	// Non-secret keys round-trip; secrets become unknown on the remote side.
	assert.Equal(t, "G-123", roundTripped.Config["measurement_id"])
	remoteSecret := requireSecret(t, roundTripped.Config, "api_secret")
	assert.True(t, remoteSecret.IsUnknown())
	assert.Equal(t, "ga4-production", roundTripped.ID)
	assert.Equal(t, "Production GA4", roundTripped.DisplayName)
	assert.Equal(t, "GA4", roundTripped.Type)
	assert.True(t, roundTripped.Enabled)
	assert.Equal(t, int64(1), roundTripped.DefinitionVersion)
}

// TestHandlerImpl_GA4RoundTripWithTransformationLink extends the round-trip to
// cover the transformation ref on both sides: spec-side parses the scalar ref
// into a PropertyRef, and MapRemoteToState resolves the remote link back to the
// same URN when the transformation is CLI-managed.
func TestHandlerImpl_GA4RoundTripWithTransformationLink(t *testing.T) {
	t.Parallel()

	registry := testRegistry(t)
	h := destination.NewHandler(nil, registry)

	// Spec side: "#transformation:my-transform" → PropertyRef with URN.
	extracted, err := h.Impl.ExtractResourcesFromSpec("x", &destination.DestinationSpec{
		ID:                "ga4",
		DisplayName:       "GA4",
		Type:              "GA4",
		DefinitionVersion: lo.ToPtr[int64](1),
		Transformation:    "#transformation:my-transform",
		Config:            map[string]any{"api_secret": "s"},
	})
	require.NoError(t, err)
	specRef := extracted["ga4"].Transformation
	require.NotNil(t, specRef)
	expectedURN := resources.URN("my-transform", ttypes.TransformationResourceType)
	assert.Equal(t, expectedURN, specRef.URN)
	assert.Equal(t, "id", specRef.Property)

	// State side: remote link "trans-1" resolves to the same URN.
	resolver := urnResolver{transformationURNByID: map[string]string{
		"trans-1": expectedURN,
	}}
	remote := &destination.RemoteDestination{Destination: &client.Destination{
		ID:             "dst-1",
		ExternalID:     "ga4",
		Name:           "GA4",
		Type:           "GA4",
		Version:        1,
		Config:         []byte(`{"apiSecret":"s"}`),
		Transformation: &client.DestinationTransformationLink{ID: "trans-1"},
	}}

	resource, state, err := h.Impl.MapRemoteToState(remote, resolver)
	require.NoError(t, err)
	require.NotNil(t, resource.Transformation)
	assert.Equal(t, expectedURN, resource.Transformation.URN)
	assert.Equal(t, "id", resource.Transformation.Property)
	assert.Equal(t, "trans-1", state.TransformationID)
}
