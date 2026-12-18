package connection

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/accounts"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	customerioaudience "github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/customerio_audience"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

// A Reverse ETL connection to an audience destination needs app_api_key, which
// the destination leaves to an account spec that has no value for it.
func TestValidateLinkedAccountKeysNamesTheMissingKey(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerioaudience.NewDefinition()))
	registered, err := registry.Get("customerio_audience", 1)
	require.NoError(t, err)

	graph := resources.NewGraph()
	graph.AddResource(resources.NewResource("cio", accounts.AccountResourceType, resources.ResourceData{}, nil,
		resources.WithRawData(&accounts.AccountResource{
			ID: "cio", AccountDefinitionName: "DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY",
			Config: map[string]any{"siteId": "s", "region": "US", "apiKey": "k"},
		})))
	config := map[string]any{"rudder_account_id": &resources.PropertyRef{URN: resources.URN("cio", accounts.AccountResourceType)}}

	assert.Equal(t, []rules.ValidationResult{{
		Reference: "/ref",
		Message: "destination 'audience' takes app_api_key from account 'cio', which has no value for it: " +
			"a 'warehouse' source connecting in cloud mode needs it",
	}}, ValidateLinkedAccountKeys(graph, registered, "/ref", "audience", "warehouse", config))

	// An account outside the project cannot be checked here.
	config["rudder_account_id"] = "2remoteID"
	assert.Empty(t, ValidateLinkedAccountKeys(graph, registered, "/ref", "audience", "warehouse", config))
}
