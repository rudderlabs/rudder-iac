package customerioaudience

import (
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/common"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/converter"
)

// customerioAudienceV2Config mirrors integrations-config's version 2 schema:
// the credentials and the region live in a
// DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY account, so the destination has
// neither. The account always stores a region, which config-backend lays over
// the destination config, so a destination region would never take effect.
// rudder_account_id carries no pattern, as in the other definitions that take
// an account reference: validation reads "#account:<id>" before it resolves,
// and a length limit would cap the spec id.
type customerioAudienceV2Config struct {
	RudderAccountID   string                   `mapstructure:"rudder_account_id" validate:"required"`
	ConnectionMode    common.ConnectionMode    `mapstructure:"connection_mode"`
	ConsentManagement common.ConsentManagement `mapstructure:"consent_management"`
}

// NewDefinitionV2 returns version 2 of the Customer.io Audience destination
// definition, which takes a linked account instead of inline keys.
// config-backend accepts it only on a workspace with the server flag
// AMP_enable-customerio-audience-v2-destination, and answers a create on any
// other workspace with 403.
func NewDefinitionV2() *definitions.DestinationDefinition {
	properties := []converter.ConfigProperty{
		converter.Simple("rudderAccountId", "rudder_account_id"),
	}
	properties = append(properties, common.ConnectionModeProperties(sourceTypes)...)
	properties = append(properties, common.Properties(sourceTypes)...)

	return &definitions.DestinationDefinition{
		Type:        "customerio_audience",
		DisplayName: "Customer.io Audience",
		APIType:     "CUSTOMERIO_AUDIENCE",
		Version:     2,
		Properties:  properties,
		NewConfig: func() any {
			return &customerioAudienceV2Config{}
		},
		SourceTypes:     append([]string(nil), sourceTypes...),
		ConnectionModes: connectionModes,
		// db-config.json config.syncBehaviours is the same in both versions.
		SyncBehaviours: []string{"mirror"},
	}
}
