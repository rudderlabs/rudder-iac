package customerioaudience

import (
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/common"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/converter"
)

// Warehouse-only destinations may declare warehouse when integrations-config has
// no event-stream source types for them. The CLI cannot produce that source token
// yet, so keep these definitions unverified until warehouse/account-linked apply
// flows can be proven against a live stack. Current examples are
// customerio_audience and bingads_offline_conversions.
var sourceTypes = []string{
	common.SourceTypeWarehouse,
}

var connectionModes = map[string][]string{
	common.SourceTypeWarehouse: {"cloud"},
}

// connectionRequiredKeys repeats the four credentials the config model
// requires, so a Reverse ETL connection to a destination that links an account
// checks the account spec holds a value for each.
var connectionRequiredKeys = map[string]map[string][]string{
	common.SourceTypeWarehouse: {"cloud": {"site_id", "api_key", "app_api_key", "region"}},
}

// customerioAudienceConfig is the local YAML config model. Field set mirrors
// integrations-config destinations/customerio_audience defaultConfig;
// validation constraints mirror overlapping schema.json rules.
type customerioAudienceConfig struct {
	// rudder_account_id links a DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY
	// account, whose siteId, apiKey, appApiKey and region delivery merges over
	// this config, so none of the four is required beside it. Which of them
	// may still be written beside it depends on which the account holds as
	// secrets, which the accounts registry decides.
	RudderAccountID   string                   `mapstructure:"rudder_account_id" validate:"omitempty,pattern=single_line_100"`
	SiteID            string                   `mapstructure:"site_id" validate:"required_without=RudderAccountID,omitempty,pattern=single_line_100"`
	APIKey            string                   `mapstructure:"api_key" validate:"required_without=RudderAccountID,omitempty,pattern=single_line_100"`
	AppAPIKey         string                   `mapstructure:"app_api_key" validate:"required_without=RudderAccountID,omitempty,pattern=single_line_100"`
	Region            string                   `mapstructure:"region" validate:"required_without=RudderAccountID,omitempty,oneof=US EU"`
	ConnectionMode    common.ConnectionMode    `mapstructure:"connection_mode"`
	ConsentManagement common.ConsentManagement `mapstructure:"consent_management"`
}

// NewDefinition returns the Customer.io Audience destination definition.
func NewDefinition() *definitions.DestinationDefinition {
	properties := []converter.ConfigProperty{
		converter.Simple("rudderAccountId", "rudder_account_id"),
		converter.Simple("siteId", "site_id"),
		converter.Simple("apiKey", "api_key"),
		converter.Simple("appApiKey", "app_api_key"),
		converter.Simple("region", "region"),
	}
	properties = append(properties, common.ConnectionModeProperties(sourceTypes)...)
	properties = append(properties, common.Properties(sourceTypes)...)

	return &definitions.DestinationDefinition{
		Type:        "customerio_audience",
		DisplayName: "Customer.io Audience",
		APIType:     "CUSTOMERIO_AUDIENCE",
		Version:     1,
		Properties:  properties,
		SecretKeys:  []string{"app_api_key", "api_key", "site_id"},
		// The local keys of the DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY
		// account's siteId, apiKey, appApiKey and region.
		AccountKeys: []string{"site_id", "api_key", "app_api_key", "region"},
		NewConfig: func() any {
			return &customerioAudienceConfig{}
		},
		SourceTypes:            append([]string(nil), sourceTypes...),
		ConnectionModes:        connectionModes,
		ConnectionRequiredKeys: connectionRequiredKeys,
		// db-config.json config.syncBehaviours; supportsVisualMapper is absent
		// upstream. rETL connections run the destination-specific flow (retl
		// ClassifyFlow), which takes mirror.
		SyncBehaviours: []string{"mirror"},
	}
}
