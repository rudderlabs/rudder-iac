package accounts

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/go-viper/mapstructure/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/secret"
	"github.com/rudderlabs/rudder-iac/cli/internal/syncer/differ"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

const customerioAudienceDefinition = "DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY"

func TestCustomerioAudienceAccountIsRegisteredAndNotOAuth(t *testing.T) {
	assert.True(t, IsRegisteredDefinition(customerioAudienceDefinition))
	assert.False(t, IsOAuthDefinition(customerioAudienceDefinition))

	definitionType, ok := DefinitionType(customerioAudienceDefinition)
	require.True(t, ok)
	assert.Equal(t, "customerio_audience", definitionType)
}

// Delivery merges the account flat over the destination config, so the keys
// are the destination's API config keys: siteId and region are options,
// apiKey and appApiKey are secrets.
func TestCustomerioAudienceAccountCreateSplitsOptionsFromSecrets(t *testing.T) {
	apiKey, appAPIKey := secret.New("api-key-1"), secret.New("app-api-key-1")
	m := &mockStore{createReturnID: "remote-1"}
	h := &HandlerImpl{store: m}

	state, err := h.Create(context.Background(), &AccountResource{
		ID: "cio", Name: "Customer.io", AccountDefinitionName: customerioAudienceDefinition,
		Config: map[string]any{"siteId": "site-1", "region": "US", "apiKey": &apiKey, "appApiKey": &appAPIKey},
	})
	require.NoError(t, err)
	assert.Equal(t, &AccountState{ID: "remote-1"}, state)

	var options, secrets map[string]any
	require.NoError(t, json.Unmarshal(m.created.Options, &options))
	require.NoError(t, json.Unmarshal(m.created.Secret, &secrets))
	assert.Equal(t, map[string]any{"siteId": "site-1", "region": "US"}, options)
	assert.Equal(t, map[string]any{"apiKey": "api-key-1", "appApiKey": "app-api-key-1"}, secrets)
	assert.Equal(t, customerioAudienceDefinition, m.created.AccountDefinitionName)
	assert.Equal(t, "cio", m.created.ExternalID)
}

// The API never returns a secret, so both are unknown in remote state and
// re-sent on apply, as for the SOURCE_POSTGRES password.
func TestCustomerioAudienceAccountRemoteSecretsAreUnknown(t *testing.T) {
	acc := &client.Account{
		ID: "remote-1", ExternalID: "cio", Name: "Customer.io",
		Options: json.RawMessage(`{"siteId":"site-1","region":"EU"}`),
	}
	acc.Definition.Name = customerioAudienceDefinition

	res, state, err := (&HandlerImpl{}).MapRemoteToState(&RemoteAccount{Account: acc}, nil)
	require.NoError(t, err)
	assert.Equal(t, &AccountState{ID: "remote-1"}, state)
	assert.Equal(t, "site-1", res.Config["siteId"])
	assert.Equal(t, "EU", res.Config["region"])
	for _, key := range []string{"apiKey", "appApiKey"} {
		s, ok := res.Config[key].(*secret.String)
		require.True(t, ok, "%s should be wrapped as *secret.String", key)
		assert.True(t, s.IsUnknown())
	}
}

func TestCustomerioAudienceAccountExportMasksBothSecrets(t *testing.T) {
	acc := &client.Account{
		ID: "remote-1", Name: "Customer.io", WorkspaceID: "ws-1",
		Options: json.RawMessage(`{"siteId":"site-1","region":"US"}`),
	}
	acc.Definition.Name = customerioAudienceDefinition

	spec, err := (&HandlerImpl{}).toExportSpecMap("cio_audience", &RemoteAccount{Account: acc})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"id":                      "cio_audience",
		"name":                    "Customer.io",
		"account_definition_name": customerioAudienceDefinition,
		"config": map[string]any{
			"siteId":    "site-1",
			"region":    "US",
			"apiKey":    "{{ .CIO_AUDIENCE_APIKEY }}",
			"appApiKey": "{{ .CIO_AUDIENCE_APPAPIKEY }}",
		},
	}, spec)
}

func TestCustomerioAudienceAccountValidation(t *testing.T) {
	validate := func(config map[string]any) []rules.ValidationResult {
		return NewSpecSyntaxValidRule().Validate(&rules.ValidationContext{
			Kind: AccountSpecKind, Version: "rudder/v1",
			Spec: map[string]any{
				"id": "cio", "name": "Customer.io", "account_definition_name": customerioAudienceDefinition,
				"config": config,
			},
		})
	}

	assert.Empty(t, validate(map[string]any{"siteId": "site-1", "region": "EU", "apiKey": "k", "appApiKey": "a"}))

	// The server stores the schema's US default, so an omitted region would
	// drift on every plan. The CLI requires it instead.
	assert.Equal(t, []rules.ValidationResult{
		{Reference: "/spec/config/region", Message: "'region' is required for DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY accounts"},
	}, validate(map[string]any{"siteId": "site-1", "apiKey": "k", "appApiKey": "a"}))

	assert.Equal(t, []rules.ValidationResult{
		{Reference: "/spec/config/siteId", Message: "'siteId' is required for DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY accounts"},
	}, validate(map[string]any{"region": "US", "apiKey": "k", "appApiKey": "a"}))

	assert.Equal(t, []rules.ValidationResult{
		{Reference: "/spec/config/appApiKey", Message: "'appApiKey' is required for DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY accounts"},
	}, validate(map[string]any{"siteId": "site-1", "region": "US", "apiKey": "k"}))
}

// The spec and the server's copy of the same account compare equal, so plan
// shows only the always re-applied secrets.
func TestCustomerioAudienceAccountSpecMatchesRemoteState(t *testing.T) {
	h := &HandlerImpl{}
	fromSpec, err := h.ExtractResourcesFromSpec("x", &AccountSpec{
		ID: "cio", Name: "Customer.io", AccountDefinitionName: customerioAudienceDefinition,
		Config: map[string]any{"siteId": "site-1", "region": "US", "apiKey": "k", "appApiKey": "a"},
	})
	require.NoError(t, err)

	acc := &client.Account{
		ID: "remote-1", ExternalID: "cio", Name: "Customer.io",
		Options: json.RawMessage(`{"siteId":"site-1","region":"US"}`),
	}
	acc.Definition.Name = customerioAudienceDefinition
	fromRemote, _, err := h.MapRemoteToState(&RemoteAccount{Account: acc}, nil)
	require.NoError(t, err)

	var specData, remoteData map[string]any
	require.NoError(t, mapstructure.Decode(fromSpec["cio"], &specData))
	require.NoError(t, mapstructure.Decode(fromRemote, &remoteData))
	diffs, secretOnly := differ.CompareData(specData, remoteData)
	assert.True(t, secretOnly, "only the secrets may differ: %v", diffs)
}

// A reference names an account spec, which only a registered destination
// definition can back. The source definitions carry warehouse types that are
// also destination type names, and the name prefix keeps them out.
func TestSupportsReference(t *testing.T) {
	assert.True(t, SupportsReference("customerio_audience"))
	assert.True(t, SupportsReference("google_adwords_offline_conversions"))
	for _, destinationType := range []string{"postgres", "snowflake", "bigquery", "customerio", "linkedin_ads"} {
		assert.False(t, SupportsReference(destinationType), destinationType)
	}
}

func TestCanCreateFor(t *testing.T) {
	assert.True(t, CanCreateFor("customerio_audience"))
	// The Google Ads account is OAuth, so it can only be adopted.
	assert.False(t, CanCreateFor("google_adwords_offline_conversions"))
	assert.False(t, CanCreateFor("postgres"))
	assert.False(t, CanCreateFor("webhook"))
}
