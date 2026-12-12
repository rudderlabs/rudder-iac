package http

import (
	"reflect"

	"github.com/go-playground/validator/v10"

	"github.com/rudderlabs/rudder-iac/cli/internal/provider/rules/funcs"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/common"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/converter"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

const (
	// v2 raises the batch bound from v1's 100 to 5000.
	httpV2MaxBatchSizePattern = `^([1-9][0-9]{0,2}|[1-4][0-9]{3}|5000)$`
	// schema.json writes the header name as a negative lookahead on '$'. RE2 has
	// no lookahead, so the first character comes from the set without '$' and
	// the rest from the set with it, which is what the lookahead amounts to.
	httpV2HeaderKeyPattern = `^(?:` + httpValueSegmentPattern + `)$`
	// An event override's name, and each event it lists, must hold a non-space
	// character. '.' never matches a newline, so this keeps them on one line as
	// well. The 1..100 bound on the name is a `max` tag, not part of this.
	httpV2NonBlankPattern = `^.*\S.*$`
)

func init() {
	funcs.NewPattern(
		"http_v2_max_batch_size",
		httpV2MaxBatchSizePattern,
		"must be a string integer from 1 to 5000",
	)
	funcs.NewPattern(
		"http_v2_header_key",
		httpV2HeaderKeyPattern,
		"must be a token up to 100 characters and must not start with '$'",
	)
	funcs.NewPattern(
		"http_v2_non_blank",
		httpV2NonBlankPattern,
		"must hold a non-space character and must not contain line breaks",
	)
}

// uniqueStrings backs the http_v2_unique tag: upstream declares uniqueItems on
// supported_message_types and on an override's events. go-playground's own
// `unique` would say it, but Describe does not know that rule, so a definition
// may only reach it through a tag of its own. Giving it one also names the
// offending list in the error, which a shared custom tag cannot.
func uniqueStrings(fl validator.FieldLevel) bool {
	values, ok := fl.Field().Interface().([]string)
	if !ok {
		return false
	}

	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if _, duplicate := seen[value]; duplicate {
			return false
		}
		seen[value] = struct{}{}
	}
	return true
}

// Source types from integrations-config destinations/http/db-config.json
// supportedSourceTypes at version 2.0, restricted to the types the CLI can
// reach. v2 dropped `warehouse`, which v1 declares, so a v2 destination is not
// an rETL JSON-mapper target; an rETL connection still needs
// definition_version 1.
var sourceTypesV2 = []string{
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
}

var connectionModesV2 = map[string][]string{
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
}

// httpV2Config is the version 2.0 config surface from integrations-config
// destinations/http/schema.json.
//
// v2 carries no inline credentials: a top-level allOf forbids auth, username,
// password, bearerToken, apiKeyName and apiKeyValue outright, and the secret
// lives in a linked account named by rudder_account_id. So this definition
// declares no SecretKeys beyond the header values a user may template.
//
// oneTrustCookieCategories and ketchConsentPurposes are declared upstream but
// deliberately not modelled: the backend folds them into consentManagement and
// never stores the originals, so modelling them would diff on every plan.
type httpV2Config struct {
	APIURL                string                   `mapstructure:"api_url" validate:"required,pattern=http_api_url"`
	AuthenticationEnabled *bool                    `mapstructure:"authentication_enabled" default:"false"`
	RudderAccountID       string                   `mapstructure:"rudder_account_id" validate:"required_if=AuthenticationEnabled true,omitempty,pattern=single_line_100"`
	Method                string                   `mapstructure:"method" validate:"required,oneof=POST PUT PATCH GET DELETE"`
	Format                string                   `mapstructure:"format" validate:"required,oneof=JSON XML FORM"`
	SupportedMessageTypes []string                 `mapstructure:"supported_message_types" validate:"required,min=1,http_v2_unique,dive,oneof=identify track page screen group alias"`
	RequestBodyTemplate   string                   `mapstructure:"request_body_template" validate:"required"`
	MaxBatchSize          string                   `mapstructure:"max_batch_size" validate:"required_unless=Format FORM,omitempty,pattern=http_v2_max_batch_size"`
	QueryParams           []queryParamV2           `mapstructure:"query_params" validate:"omitempty,dive"`
	Headers               []headerV2               `mapstructure:"headers" validate:"omitempty,dive"`
	PathParams            []pathParamV2            `mapstructure:"path_params" validate:"omitempty,dive"`
	EventOverrides        []eventOverride          `mapstructure:"event_overrides" validate:"omitempty,max=20,http_v2_event_overrides,dive"`
	ConnectionMode        common.ConnectionMode    `mapstructure:"connection_mode"`
	ConsentManagement     common.ConsentManagement `mapstructure:"consent_management"`
}

// queryParamV2 and headerV2 require `to`, which schema.json states and v1 left
// optional. v2 puts no pattern on `from`, so neither does this.
type queryParamV2 struct {
	To   string `mapstructure:"to" validate:"required,pattern=http_query_param_key"`
	From string `mapstructure:"from"`
}

type headerV2 struct {
	To   string `mapstructure:"to" validate:"required,pattern=http_v2_header_key"`
	From string `mapstructure:"from"`
}

// pathParamV2 carries no pattern: v2 declares `path` as a bare string, where v1
// constrained it to a JSONPath or token.
type pathParamV2 struct {
	Path string `mapstructure:"path"`
}

// RequestBodyTemplate and MaxBatchSize are pointers so that a key written as ""
// is told apart from one left out. On a plain string omitempty swallows both,
// min=1 and the pattern never run, and the empty value reaches the API, which
// rejects requestBodyTemplate against `^[\s\S]{1,}$` and rejects maxBatchSize
// whenever the key is present under FORM.
type eventOverride struct {
	Name                string         `mapstructure:"name" validate:"required,max=100,pattern=http_v2_non_blank"`
	Events              []string       `mapstructure:"events" validate:"required,min=1,max=100,http_v2_unique,dive,pattern=http_v2_non_blank"`
	PathParams          []pathParamV2  `mapstructure:"path_params" validate:"omitempty,dive"`
	QueryParams         []queryParamV2 `mapstructure:"query_params" validate:"omitempty,dive"`
	RequestBodyTemplate *string        `mapstructure:"request_body_template" validate:"omitempty,min=1"`
	MaxBatchSize        *string        `mapstructure:"max_batch_size" validate:"omitempty,pattern=http_v2_max_batch_size"`
}

// eventOverridesValid enforces the two schema.json rules no struct tag reaches.
//
// Each override must change at least one of the four request parts, which is an
// anyOf over sibling keys. FORM sends one event per request, so no override may
// carry a batch size under that format, which reads a field outside the slice:
// required_if compares direct struct fields only, so this takes Format from
// FieldLevel.Parent() the way GA4's conditional does.
func eventOverridesValid(fl validator.FieldLevel) bool {
	overrides, ok := fl.Field().Interface().([]eventOverride)
	if !ok {
		return false
	}

	parent := fl.Parent()
	if parent.Kind() == reflect.Pointer {
		parent = parent.Elem()
	}

	var format string
	if field := parent.FieldByName("Format"); field.IsValid() {
		format = field.String()
	}

	for _, override := range overrides {
		overridesSomething := len(override.PathParams) > 0 ||
			len(override.QueryParams) > 0 ||
			override.RequestBodyTemplate != nil ||
			override.MaxBatchSize != nil
		if !overridesSomething {
			return false
		}
		if format == "FORM" && override.MaxBatchSize != nil {
			return false
		}
	}

	return true
}

// NewDefinitionV2 returns the version 2.0 HTTP Webhook destination definition.
// It is registered alongside version 1: the registry keys on (Type, Version),
// and a spec picks one through definition_version.
func NewDefinitionV2() *definitions.DestinationDefinition {
	properties := []converter.ConfigProperty{
		converter.Simple("apiUrl", "api_url"),
		converter.Simple("authenticationEnabled", "authentication_enabled"),
		converter.Simple("rudderAccountId", "rudder_account_id"),
		converter.Simple("method", "method"),
		converter.Simple("format", "format"),
		converter.Simple("supportedMessageTypes", "supported_message_types"),
		converter.Simple("requestBodyTemplate", "request_body_template"),
		converter.Simple("maxBatchSize", "max_batch_size"),
		converter.ArrayWithObjects("queryParams", "query_params", map[string]any{
			"to":   "to",
			"from": "from",
		}),
		converter.ArrayWithObjects("headers", "headers", map[string]any{
			"to":   "to",
			"from": "from",
		}),
		converter.ArrayWithObjects("pathParams", "path_params", map[string]any{
			"path": "path",
		}),
		converter.ArrayWithObjects("eventOverrides", "event_overrides", map[string]any{
			"name":                "name",
			"events":              "events",
			"requestBodyTemplate": "request_body_template",
			"maxBatchSize":        "max_batch_size",
			"pathParams":          "path_params",
			"queryParams":         "query_params",
		}),
	}
	properties = append(properties, common.ConnectionModeProperties(sourceTypesV2)...)
	properties = append(properties, common.Properties(sourceTypesV2)...)

	return &definitions.DestinationDefinition{
		Type:        "http",
		DisplayName: "HTTP Webhook",
		APIType:     "HTTP",
		Version:     2,
		Properties:  properties,
		// Credentials moved to the accounts framework, so the only config value
		// that can hold a secret is a templated header.
		SecretKeys: []string{"headers.from"},
		// A header value that is a JSONPath is read from each event.
		JSONPathSecretKeys: []string{"headers.from"},
		NewConfig: func() any {
			return &httpV2Config{}
		},
		SourceTypes:     append([]string(nil), sourceTypesV2...),
		ConnectionModes: connectionModesV2,
		ConfigValidateFuncs: []rules.CustomValidateFunc{
			{Tag: "http_v2_event_overrides", Func: eventOverridesValid},
			{Tag: "http_v2_unique", Func: uniqueStrings},
		},
	}
}
