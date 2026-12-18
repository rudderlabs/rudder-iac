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
type customerioAudienceV2Config struct {
	RudderAccountID   string                   `mapstructure:"rudder_account_id" validate:"required,pattern=single_line_100"`
	ConnectionMode    common.ConnectionMode    `mapstructure:"connection_mode"`
	ConsentManagement common.ConsentManagement `mapstructure:"consent_management"`
}

// NewDefinitionV2 returns version 2 of the Customer.io Audience destination
// definition, which takes a linked account instead of inline keys.
func NewDefinitionV2() *definitions.DestinationDefinition {
	properties := []converter.ConfigProperty{
		converter.Simple("rudderAccountId", "rudder_account_id"),
	}
	properties = append(properties, common.ConnectionModeProperties(sourceTypes)...)
	properties = append(properties, common.Properties(sourceTypes)...)

	def := NewDefinition()
	def.Version = 2
	def.Properties = properties
	def.SecretKeys = nil
	def.NewConfig = func() any {
		return &customerioAudienceV2Config{}
	}
	return def
}
