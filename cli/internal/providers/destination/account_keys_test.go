package destination

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/accounts"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/customerio"
	customerioaudience "github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/customerio_audience"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/secret"
)

func registeredFor(t *testing.T, def *definitions.DestinationDefinition) *definitions.RegisteredDefinition {
	t.Helper()
	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(def))
	registered, err := registry.Get(def.Type, def.Version)
	require.NoError(t, err)
	return registered
}

// AccountKeys is declared on the destination definition for the connect
// checks, which cannot reach the accounts registry. It has to name exactly the
// keys the registry's account definition supplies.
func TestAccountKeysMatchTheAccountsRegistry(t *testing.T) {
	t.Parallel()

	for _, def := range []*definitions.DestinationDefinition{customerio.NewDefinition(), customerioaudience.NewDefinition()} {
		t.Run(def.Type, func(t *testing.T) {
			t.Parallel()

			options, secrets := accountLocalKeys(registeredFor(t, def))
			supplied := slices.Sorted(slices.Values(append(options, secrets...)))
			assert.Equal(t, slices.Sorted(slices.Values(def.AccountKeys)), supplied)
		})
	}
}

func TestSecretKeysForFollowsTheAccountsRegistry(t *testing.T) {
	t.Parallel()

	linked := map[string]any{"rudder_account_id": "#account:cio"}
	for _, tc := range []struct {
		def            *definitions.DestinationDefinition
		unlinked       []string
		linked         []string
		accountSecrets []string
	}{
		{
			// The account holds siteID and datacenter as options and apiKey as
			// a secret, so only site_id stops being a destination secret.
			def:            customerio.NewDefinition(),
			unlinked:       []string{"api_key", "site_id"},
			linked:         []string{"api_key"},
			accountSecrets: []string{"api_key"},
		},
		{
			def:            customerioaudience.NewDefinition(),
			unlinked:       []string{"app_api_key", "api_key", "site_id"},
			linked:         []string{"app_api_key", "api_key"},
			accountSecrets: []string{"api_key", "app_api_key"},
		},
	} {
		t.Run(tc.def.Type, func(t *testing.T) {
			t.Parallel()

			registered := registeredFor(t, tc.def)
			assert.Equal(t, tc.unlinked, secretKeysFor(registered, map[string]any{}))
			assert.Equal(t, tc.linked, secretKeysFor(registered, linked))
			assert.Nil(t, linkedAccountSecretKeys(registered, map[string]any{}))
			assert.Equal(t, tc.accountSecrets, linkedAccountSecretKeys(registered, linked))
		})
	}
}

func TestAccountSecretBesideLinkIsRefused(t *testing.T) {
	t.Parallel()

	registered := registeredFor(t, customerioaudience.NewDefinition())
	assert.Equal(t, []definitions.ConfigError{
		{
			Path: "/api_key",
			Message: "'api_key' cannot be set beside 'rudder_account_id': the linked account holds it as a secret " +
				"and overrides this value at delivery, so remove it",
		},
		{
			Path: "/app_api_key",
			Message: "'app_api_key' cannot be set beside 'rudder_account_id': the linked account holds it as a secret " +
				"and overrides this value at delivery, so remove it",
		},
	}, accountSecretBesideLink(registered, map[string]any{
		"rudder_account_id": "#account:cio",
		"site_id":           "s",
		"region":            "US",
		"api_key":           "k",
		"app_api_key":       "a",
	}))
	// Without a link the keys are the destination's own.
	assert.Empty(t, accountSecretBesideLink(registered, map[string]any{"api_key": "k", "app_api_key": "a"}))
}

// accountGraph holds one account spec with the given config.
func accountGraph(definitionName string, config map[string]any) *resources.Graph {
	graph := resources.NewGraph()
	graph.AddResource(resources.NewResource("cio", accounts.AccountResourceType, resources.ResourceData{}, nil,
		resources.WithRawData(&accounts.AccountResource{ID: "cio", AccountDefinitionName: definitionName, Config: config})))
	return graph
}

func linkedTo(id string, config map[string]any) map[string]any {
	config["rudder_account_id"] = createAccountRef(resources.URN(id, accounts.AccountResourceType))
	return config
}

// Each connection checks the keys its own mode needs against the account, so
// one account serves device mode, cloud mode and Reverse ETL alike.
func TestLinkedAccountMissingKeysFollowsTheConnectionMode(t *testing.T) {
	t.Parallel()

	apiKey := secret.New("api-key-1")
	full := map[string]any{"siteID": "site-1", "datacenter": "EU", "apiKey": &apiKey}
	registered := registeredFor(t, customerio.NewDefinition())

	for _, tc := range []struct {
		name       string
		sourceType string
		mode       string
		account    map[string]any
		missing    []string
	}{
		{name: "device mode", sourceType: "android", mode: "device", account: full},
		{name: "cloud mode", sourceType: "web", mode: "cloud", account: full},
		{name: "reverse ETL", sourceType: "warehouse", mode: "cloud", account: full},
		{
			name: "cloud mode without the API key", sourceType: "web", mode: "cloud",
			account: map[string]any{"siteID": "site-1", "datacenter": "EU"},
			missing: []string{"api_key"},
		},
		{
			// Web device mode needs no credentials, so the same account serves it.
			name: "web device mode without the API key", sourceType: "web", mode: "device",
			account: map[string]any{"siteID": "site-1", "datacenter": "EU"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			config := linkedTo("cio", map[string]any{"connection_mode": map[string]any{tc.sourceType: tc.mode}})
			missing, accountID, checked := LinkedAccountMissingKeys(
				accountGraph("DESTINATION_CUSTOMERIO_API_KEY", tc.account), registered, tc.sourceType, config)
			assert.True(t, checked)
			assert.Equal(t, "cio", accountID)
			assert.Equal(t, tc.missing, missing)
		})
	}

	t.Run("a key the destination sets itself is not the account's to supply", func(t *testing.T) {
		t.Parallel()

		config := linkedTo("cio", map[string]any{"site_id": "site-2", "connection_mode": map[string]any{"web": "cloud"}})
		missing, _, _ := LinkedAccountMissingKeys(
			accountGraph("DESTINATION_CUSTOMERIO_API_KEY", map[string]any{"datacenter": "EU", "apiKey": &apiKey}),
			registered, "web", config)
		assert.Nil(t, missing)
	})
}

func TestLinkedAccountMissingKeysForAnAudienceAccountWithoutAppAPIKey(t *testing.T) {
	t.Parallel()

	apiKey := secret.New("api-key-1")
	missing, accountID, checked := LinkedAccountMissingKeys(
		accountGraph("DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY", map[string]any{"siteId": "site-1", "region": "US", "apiKey": &apiKey}),
		registeredFor(t, customerioaudience.NewDefinition()),
		"warehouse",
		linkedTo("cio", map[string]any{}),
	)
	assert.True(t, checked)
	assert.Equal(t, "cio", accountID)
	assert.Equal(t, []string{"app_api_key"}, missing)
}

// An account named by its remote ID, or a reference to no account spec, has
// no values here to check.
func TestLinkedAccountMissingKeysSkipsAnAccountOutsideTheProject(t *testing.T) {
	t.Parallel()

	registered := registeredFor(t, customerio.NewDefinition())
	for name, config := range map[string]map[string]any{
		"remote ID":   {"rudder_account_id": "2abc"},
		"missing ref": linkedTo("other", map[string]any{}),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			missing, _, checked := LinkedAccountMissingKeys(
				accountGraph("DESTINATION_CUSTOMERIO_API_KEY", map[string]any{}), registered, "web", config)
			assert.False(t, checked)
			assert.Nil(t, missing)
		})
	}
}
