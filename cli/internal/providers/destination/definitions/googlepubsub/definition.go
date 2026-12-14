package googlepubsub

import (
	"github.com/rudderlabs/rudder-iac/cli/internal/provider/rules/funcs"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/common"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/converter"
)

func init() {
	funcs.NewPattern(
		"googlepubsub_workload_identity_project_number",
		`^[0-9]{1,20}$`,
		"must be 1 to 20 digits",
	)

	// schema.json guards the reserved prefix with a (?!gcp-) lookahead, which
	// RE2 lacks, so it becomes a reject pattern.
	funcs.NewPatternWithReject(
		"googlepubsub_workload_identity_id",
		`^[a-z0-9-]{4,32}$`,
		`^gcp-`,
		"must be 4 to 32 lowercase letters, digits or hyphens, and must not start with 'gcp-'",
	)

	funcs.NewPattern(
		"googlepubsub_service_account_email",
		`^[a-z][a-z0-9-]{4,28}[a-z0-9]@[a-z][a-z0-9-]{4,28}[a-z0-9]\.iam\.gserviceaccount\.com$`,
		"must be a service account email ending in '.iam.gserviceaccount.com'",
	)
}

// Source types from integrations-config destinations/googlepubsub/db-config.json
// supportedSourceTypes, restricted to types the CLI event-stream provider owns.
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

// googlePubSubConfig is the local YAML config model. Field set mirrors
// integrations-config destinations/googlepubsub defaultConfig; validation
// constraints mirror schema.json.
//
// The workload_identity_* fields use plain pattern= rather than
// dynamic_or_pattern: schema.json declares their bare regexes, so the backend
// rejects a template there.
type googlePubSubConfig struct {
	ProjectID                            string                   `mapstructure:"project_id" validate:"required,dynamic_or_pattern=single_line_100"`
	AuthMethod                           string                   `mapstructure:"auth_method" validate:"omitempty,oneof=serviceAccountKey workloadIdentityFederation" default:"serviceAccountKey"`
	Credentials                          string                   `mapstructure:"credentials" validate:"required_if=AuthMethod serviceAccountKey"`
	WorkloadIdentityProjectNumber        string                   `mapstructure:"workload_identity_project_number" validate:"required_if=AuthMethod workloadIdentityFederation,omitempty,pattern=googlepubsub_workload_identity_project_number"`
	WorkloadIdentityPoolID               string                   `mapstructure:"workload_identity_pool_id" validate:"required_if=AuthMethod workloadIdentityFederation,omitempty,pattern=googlepubsub_workload_identity_id"`
	WorkloadIdentityProviderID           string                   `mapstructure:"workload_identity_provider_id" validate:"required_if=AuthMethod workloadIdentityFederation,omitempty,pattern=googlepubsub_workload_identity_id"`
	WorkloadIdentityTargetServiceAccount string                   `mapstructure:"workload_identity_target_service_account" validate:"omitempty,pattern=googlepubsub_service_account_email"`
	EventToTopicMap                      []eventMapping           `mapstructure:"event_to_topic_map" validate:"omitempty,dive"`
	EventToAttributeMap                  []eventMapping           `mapstructure:"event_to_attribute_map" validate:"omitempty,dive"`
	ConnectionMode                       common.ConnectionMode    `mapstructure:"connection_mode"`
	ConsentManagement                    common.ConsentManagement `mapstructure:"consent_management"`
}

type eventMapping struct {
	From string `mapstructure:"from" validate:"omitempty,dynamic_or_pattern=single_line_100"`
	To   string `mapstructure:"to" validate:"omitempty,dynamic_or_pattern=single_line_100"`
}

// NewDefinition returns the Google Cloud Pub/Sub destination definition.
func NewDefinition() *definitions.DestinationDefinition {
	properties := []converter.ConfigProperty{
		converter.Simple("projectId", "project_id"),
		converter.Simple("authMethod", "auth_method"),
		converter.Simple("credentials", "credentials"),
		converter.Simple("workloadIdentityProjectNumber", "workload_identity_project_number"),
		converter.Simple("workloadIdentityPoolId", "workload_identity_pool_id"),
		converter.Simple("workloadIdentityProviderId", "workload_identity_provider_id"),
		converter.Simple("workloadIdentityTargetServiceAccount", "workload_identity_target_service_account"),
		converter.ArrayWithObjects("eventToTopicMap", "event_to_topic_map", map[string]any{
			"from": "from",
			"to":   "to",
		}),
		converter.ArrayWithObjects("eventToAttributesMap", "event_to_attribute_map", map[string]any{
			"from": "from",
			"to":   "to",
		}),
	}
	properties = append(properties, common.ConnectionModeProperties(sourceTypes)...)
	properties = append(properties, common.Properties(sourceTypes)...)

	return &definitions.DestinationDefinition{
		Type:        "googlepubsub",
		DisplayName: "Google Cloud Pub/Sub",
		APIType:     "GOOGLEPUBSUB",
		Version:     1,
		Properties:  properties,
		SecretKeys:  []string{"credentials"},
		NewConfig: func() any {
			return &googlePubSubConfig{}
		},
		SourceTypes:     append([]string(nil), sourceTypes...),
		ConnectionModes: connectionModes,
	}
}
