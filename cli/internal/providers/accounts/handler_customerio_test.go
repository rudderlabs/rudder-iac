package accounts

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/secret"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

// customerioDefinitions are the two non-OAuth destination definitions, with a
// complete config each. Their keys are the destination's own API config keys,
// since delivery merges the account flat over the destination config.
var customerioDefinitions = []struct {
	name    string
	options map[string]any
	secrets map[string]any
}{
	{
		name:    "DESTINATION_CUSTOMERIO_API_KEY",
		options: map[string]any{"siteID": "site-1", "datacenter": "EU"},
		secrets: map[string]any{"apiKey": "api-key-1"},
	},
	{
		name:    "DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY",
		options: map[string]any{"siteId": "site-1", "region": "US"},
		secrets: map[string]any{"apiKey": "api-key-1", "appApiKey": "app-api-key-1"},
	},
}

func TestCustomerioAccountCreateSplitsOptionsFromSecrets(t *testing.T) {
	for _, def := range customerioDefinitions {
		t.Run(def.name, func(t *testing.T) {
			config := map[string]any{}
			for key, value := range def.options {
				config[key] = value
			}
			for key, value := range def.secrets {
				s := secret.New(value.(string))
				config[key] = &s
			}
			m := &mockStore{createReturnID: "remote-1"}
			h := &HandlerImpl{store: m}

			state, err := h.Create(context.Background(), &AccountResource{
				ID: "cio", Name: "Customer.io", AccountDefinitionName: def.name, Config: config,
			})
			require.NoError(t, err)
			assert.Equal(t, &AccountState{ID: "remote-1"}, state)

			var opts, sec map[string]any
			require.NoError(t, json.Unmarshal(m.created.Options, &opts))
			require.NoError(t, json.Unmarshal(m.created.Secret, &sec))
			assert.Equal(t, def.options, opts)
			assert.Equal(t, def.secrets, sec)
			assert.Equal(t, def.name, m.created.AccountDefinitionName)
			assert.Equal(t, "cio", m.created.ExternalID)
		})
	}
}

// Every secret is absent from the API response, so each is unknown in remote
// state and re-sent on apply, as for the warehouse accounts.
func TestCustomerioAccountRemoteSecretsAreUnknown(t *testing.T) {
	for _, def := range customerioDefinitions {
		t.Run(def.name, func(t *testing.T) {
			options, err := json.Marshal(def.options)
			require.NoError(t, err)
			acc := &client.Account{ID: "remote-1", ExternalID: "cio", Name: "Customer.io", Options: options}
			acc.Definition.Name = def.name

			res, state, err := (&HandlerImpl{}).MapRemoteToState(&RemoteAccount{Account: acc}, nil)
			require.NoError(t, err)
			assert.Equal(t, &AccountState{ID: "remote-1"}, state)
			for key, value := range def.options {
				assert.Equal(t, value, res.Config[key])
			}
			for key := range def.secrets {
				s, ok := res.Config[key].(*secret.String)
				require.True(t, ok, "%s should be wrapped as *secret.String", key)
				assert.True(t, s.IsUnknown())
			}
		})
	}
}

func TestCustomerioAccountExportMasksEverySecret(t *testing.T) {
	acc := &client.Account{
		ID: "remote-1", Name: "Customer.io", WorkspaceID: "ws-1",
		Options: json.RawMessage(`{"siteId":"site-1","region":"US"}`),
	}
	acc.Definition.Name = "DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY"

	spec, err := (&HandlerImpl{}).toExportSpecMap("cio_audience", &RemoteAccount{Account: acc})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{
		"id":                      "cio_audience",
		"name":                    "Customer.io",
		"account_definition_name": "DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY",
		"config": map[string]any{
			"siteId":    "site-1",
			"region":    "US",
			"apiKey":    "{{ .CIO_AUDIENCE_APIKEY }}",
			"appApiKey": "{{ .CIO_AUDIENCE_APPAPIKEY }}",
		},
	}, spec)
}

// A managed Customer.io account is listed like any other, not dropped as an
// unknown definition.
func TestCustomerioAccountIsListedAsManaged(t *testing.T) {
	cio := client.Account{ID: "remote-1", ExternalID: "cio"}
	cio.Definition.Name = "DESTINATION_CUSTOMERIO_API_KEY"
	h := &HandlerImpl{store: &mockStore{accounts: []client.Account{cio}}}

	managed, err := h.LoadRemoteResources(context.Background())
	require.NoError(t, err)
	assert.Equal(t, []*RemoteAccount{{Account: &cio}}, managed)
}

func TestCustomerioAccountRequiresItsOptionsAndSecrets(t *testing.T) {
	results := NewSpecSyntaxValidRule().Validate(&rules.ValidationContext{
		Kind: AccountSpecKind, Version: "rudder/v1",
		Spec: map[string]any{
			"id": "cio", "name": "Customer.io", "account_definition_name": "DESTINATION_CUSTOMERIO_API_KEY",
			"config": map[string]any{"siteID": "site-1"},
		},
	})
	assert.Equal(t, []rules.ValidationResult{
		{Reference: "/spec/config/datacenter", Message: "'datacenter' is required for DESTINATION_CUSTOMERIO_API_KEY accounts"},
		{Reference: "/spec/config/apiKey", Message: "'apiKey' is required for DESTINATION_CUSTOMERIO_API_KEY accounts"},
	}, results)
}

// Only a destination definition backs a destination, which is what keeps a
// Postgres source account out of a postgres destination's rudder_account_id.
func TestBacksDestinationType(t *testing.T) {
	assert.True(t, BacksDestinationType("DESTINATION_CUSTOMERIO_API_KEY", "customerio"))
	assert.True(t, BacksDestinationType("DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY", "customerio_audience"))
	assert.True(t, BacksDestinationType("DESTINATION_GOOGLE_ADWORDS_OFFLINE_CONVERSIONS_OAUTH", "google_adwords_offline_conversions"))
	assert.False(t, BacksDestinationType("DESTINATION_CUSTOMERIO_API_KEY", "customerio_audience"))
	assert.False(t, BacksDestinationType("SOURCE_POSTGRES", "postgres"))
	assert.False(t, BacksDestinationType("DESTINATION_UNKNOWN", "customerio"))
}
