package zendeskv2

import (
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/common"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/converter"
)

// Keep v1's supported source types, including warehouse for Reverse ETL.
var sourceTypes = []string{
	common.SourceTypeAndroid,
	common.SourceTypeAndroidKotlin,
	common.SourceTypeIOS,
	common.SourceTypeIOSSwift,
	common.SourceTypeWeb,
	common.SourceTypeUnity,
	common.SourceTypeReactNative,
	common.SourceTypeFlutter,
	common.SourceTypeCordova,
	common.SourceTypeCloud,
	common.SourceTypeWarehouse,
}

var connectionModes = map[string][]string{
	common.SourceTypeAndroid:       {"cloud"},
	common.SourceTypeAndroidKotlin: {"cloud"},
	common.SourceTypeIOS:           {"cloud"},
	common.SourceTypeIOSSwift:      {"cloud"},
	common.SourceTypeWeb:           {"cloud"},
	common.SourceTypeUnity:         {"cloud"},
	common.SourceTypeReactNative:   {"cloud"},
	common.SourceTypeFlutter:       {"cloud"},
	common.SourceTypeCordova:       {"cloud"},
	common.SourceTypeCloud:         {"cloud"},
	common.SourceTypeWarehouse:     {"cloud"},
}

// Legacy consent blocks are rewritten into consentManagement by the backend;
// modelling them would make the next plan differ from what the backend stores.
type zendeskConfig struct {
	RudderAccountID             string                   `mapstructure:"rudder_account_id" validate:"required,pattern=single_line_100"`
	SourceName                  string                   `mapstructure:"source_name" validate:"omitempty,dynamic_or_pattern=single_line_100"`
	CreateUsersAsVerified       *bool                    `mapstructure:"create_users_as_verified" default:"false"`
	SendGroupCallsWithoutUserID *bool                    `mapstructure:"send_group_calls_without_user_id" default:"false"`
	RemoveUsersFromOrganization *bool                    `mapstructure:"remove_users_from_organization" default:"false"`
	SearchByExternalID          *bool                    `mapstructure:"search_by_external_id" default:"false"`
	ConnectionMode              common.ConnectionMode    `mapstructure:"connection_mode"`
	ConsentManagement           common.ConsentManagement `mapstructure:"consent_management"`
}

// NewDefinition returns the OAuth-backed Zendesk destination definition.
func NewDefinition() *definitions.DestinationDefinition {
	properties := []converter.ConfigProperty{
		converter.Simple("rudderAccountId", "rudder_account_id"),
		converter.Simple("sourceName", "source_name"),
		converter.Simple("createUsersAsVerified", "create_users_as_verified"),
		converter.Simple("sendGroupCallsWithoutUserId", "send_group_calls_without_user_id"),
		converter.Simple("removeUsersFromOrganization", "remove_users_from_organization"),
		converter.Simple("searchByExternalId", "search_by_external_id"),
	}
	properties = append(properties, common.ConnectionModeProperties(sourceTypes)...)
	properties = append(properties, common.Properties(sourceTypes)...)

	return &definitions.DestinationDefinition{
		Type:        "zendesk",
		DisplayName: "Zendesk",
		APIType:     "ZENDESK",
		Version:     2,
		Properties:  properties,
		NewConfig: func() any {
			return &zendeskConfig{}
		},
		SourceTypes:     append([]string(nil), sourceTypes...),
		ConnectionModes: connectionModes,
	}
}
