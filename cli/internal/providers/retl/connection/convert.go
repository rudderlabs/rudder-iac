package connection

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"regexp"

	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/samber/lo"
)

// The mapping targets config-backend reserves for identifiers, per flow —
// src/modules/retl/api-gateway/connection-config/constants.ts and assembler.ts.
// The JSON mapper reserves IDENTIFIER_TARGETS, exactly [user_id, anonymous_id],
// and treats context.externalId[0].id as an ordinary target. Object mapping
// reserves the two targets it synthesises from the single identifier, user_id
// and SYSTEM_CONSTANTS.id, and never writes an anonymous_id mapping at all — so
// a user mapping aimed at anonymous_id round-trips fine there. Exported so the
// connection validation rules name the same targets rather than repeating the
// literals.
const (
	UserIDTarget      = "user_id"
	AnonymousIDTarget = "anonymous_id"
	ExternalIDTarget  = "context.externalId[0].id"
)

// ErrUnrepresentableConfig marks a remote connection that the supported spec
// contract cannot express. Import and export use errors.Is to skip the row
// explicitly rather than emit a spec that would fail validation or re-diff on
// every apply; matching on message text would be fragile.
var ErrUnrepresentableConfig = errors.New("connection config cannot be represented as a spec")

// checkObjectMappingFlow reports user input the object mapping flow cannot
// carry. Constants and events belong to the JSON mapper only, and the API
// rejects a body carrying either alongside an object.
//
// Normalization has already turned an empty list into nil, so anything left
// here was genuinely supplied. Omitting it instead of reporting it would lose
// user input silently, which is the one thing these conversions must not do.
// The connection semantic rule rejects the same combination at spec load; this
// check stands because a remote row reaches export and import without ever
// passing through the spec rules.
func checkObjectMappingFlow(config ConfigSpec) error {
	if config.DestinationConfig != nil {
		return nil
	}
	if config.Object == nil {
		return nil
	}
	if len(config.Constants) > 0 {
		return errors.New("constants are not supported with object mapping")
	}
	if config.Event != nil {
		return errors.New("event is not supported with object mapping")
	}
	return nil
}

// checkDestinationSpecificFlow is checkObjectMappingFlow's counterpart for the
// destination-specific flow, which destination_config marks. The API refuses
// a top-level object, an event or constants on that flow, and the CLI refuses
// a cursor column because the flow does not support one yet; the connection
// semantic rule rejects the same fields at spec load.
func checkDestinationSpecificFlow(config ConfigSpec) error {
	if config.DestinationConfig == nil {
		return nil
	}
	switch {
	case config.Object != nil:
		return errors.New("object is not supported with a destination-specific flow; set destination_config instead")
	case len(config.Constants) > 0:
		return errors.New("constants are not supported with a destination-specific flow")
	case config.Event != nil:
		return errors.New("event is not supported with a destination-specific flow")
	case config.CursorColumn != "":
		return errors.New("cursor_column is not supported with a destination-specific flow")
	}
	return nil
}

// checkFlowFields reports user input the flow the config describes cannot
// carry.
func checkFlowFields(config ConfigSpec) error {
	if err := checkDestinationSpecificFlow(config); err != nil {
		return err
	}
	return checkObjectMappingFlow(config)
}

// endpointIDFromData reads one of the two endpoint ids out of a graph entry. The
// syncer dereferences the spec's PropertyRefs before the lifecycle runs, so
// anything but a nonempty string here means the reference never resolved and
// the request would be built against a dangling endpoint.
func endpointIDFromData(data resources.ResourceData, key string) (string, error) {
	id, ok := data[key].(string)
	if !ok || id == "" {
		return "", fmt.Errorf("connection data: %q is not a resolved endpoint id (got %T)", key, data[key])
	}
	return id, nil
}

func enabledFromData(data resources.ResourceData) (bool, error) {
	value, ok := data[EnabledKey].(bool)
	if !ok {
		return false, fmt.Errorf("connection data: %q is not a bool (got %T)", EnabledKey, data[EnabledKey])
	}
	return value, nil
}

// toCreateRequest builds the flattened POST /v2/retl-connections body: the API
// takes every setting at the top level and derives the flow itself from the
// destination and the object, so there is no nested config field to fill.
// The handler stamps ExternalID, which is the local id it owns.
func toCreateRequest(data resources.ResourceData) (*retlClient.CreateRETLConnectionRequest, error) {
	sourceID, err := endpointIDFromData(data, SourceKey)
	if err != nil {
		return nil, err
	}

	destinationID, err := endpointIDFromData(data, DestinationKey)
	if err != nil {
		return nil, err
	}

	enabled, err := enabledFromData(data)
	if err != nil {
		return nil, err
	}

	config, err := configFromMap(data[ConfigKey])
	if err != nil {
		return nil, err
	}

	if err := checkFlowFields(config); err != nil {
		return nil, fmt.Errorf("connection create: %w", err)
	}
	// CreateConnection refuses a body with no schedule type. Catching it here
	// keeps a replacement from deleting the live connection for a create the
	// client was never going to send.
	if config.Schedule.Type == "" {
		return nil, errors.New("connection create: schedule.type is required")
	}

	request := &retlClient.CreateRETLConnectionRequest{
		SourceID:      sourceID,
		DestinationID: destinationID,
		Enabled:       &enabled,
		Schedule:      toAPISchedule(config.Schedule),
		SyncBehaviour: lo.ToPtr(retlClient.SyncBehaviour(config.SyncBehaviour)),
		Identifiers:   toAPIMappings(config.Identifiers),
		Mappings:      toAPIMappings(config.Mappings),
		Event:         toAPIEvent(config.Event),
		CursorColumn:  config.CursorColumn,
		Object:        lo.FromPtr(config.Object),
	}
	if config.DestinationConfig != nil {
		request.DestinationConfig, err = toAPIDestinationConfig(config.DestinationConfig)
		if err != nil {
			return nil, fmt.Errorf("connection create: %w", err)
		}
	}
	// Constants belong to the JSON mapper flow only; the per-flow allow-list
	// rejects them on any other create just as it does on update.
	if usesJSONMapper(config) {
		request.Constants = toAPIConstants(config.Constants)
	}
	// The config map is canonical, so sync settings are present only when they
	// differ from what the server fills in by itself.
	if config.SyncSettings != nil {
		request.SyncSettings = toAPISyncSettings(config.SyncSettings, nil)
	}
	return request, nil
}

// toUpdateRequest builds the PUT body from the desired graph entry and the
// stored state. Only the mutable fields exist on the request type, so the
// immutable ones — endpoints, syncBehaviour, object, event, cursorColumn and
// destinationConfig — cannot leak into it; the API rejects a body carrying them
// even unchanged.
// Mappings and constants travel as pointers so that clearing them serializes
// as an empty array instead of vanishing through omitempty, which the server
// reads as "keep what is stored".
//
// constantsMutable is false for a legacy JSON mapper connection to a
// Customer.io destination: the backend refuses constants in any update of a
// connection to that destination, so they are never sent and a change to them
// is refused here.
func toUpdateRequest(data, state resources.ResourceData, constantsMutable bool) (*retlClient.UpdateRETLConnectionRequest, error) {
	enabled, err := enabledFromData(data)
	if err != nil {
		return nil, err
	}

	config, err := configFromMap(data[ConfigKey])
	if err != nil {
		return nil, err
	}

	stored, err := configFromMap(state[ConfigKey])
	if err != nil {
		return nil, fmt.Errorf("reading stored connection config: %w", err)
	}

	if err := checkFlowFields(config); err != nil {
		return nil, fmt.Errorf("connection update: %w", err)
	}
	if err := checkImmutableUnchanged(config, stored); err != nil {
		return nil, err
	}

	request := &retlClient.UpdateRETLConnectionRequest{
		Enabled:     &enabled,
		Schedule:    toAPISchedule(config.Schedule),
		Identifiers: toAPIMappings(config.Identifiers),
		Mappings:    lo.ToPtr(toAPIMappings(config.Mappings)),
	}
	// Constants are mutable on the JSON mapper flow alone, and the backend
	// refuses any value that is not undefined, so an empty list counts:
	// MUTABLE_UPDATE_FIELDS_BY_FLOW lists constants for that one flow and the
	// check is `request[key] !== undefined` (config-backend
	// retl/api-gateway/connection-config/assembler.ts).
	//
	// An absent object does not mean the JSON mapper. A visual-mapper-v2
	// connection carries no object either, so keying off that sent
	// `"constants": []` on every v2 update and the API answered
	// 400 validation/immutable-field: constants — every enable, schedule change
	// and mapping edit. Sending the key only when there are constants to set,
	// or stored ones to clear, leaves it off the body entirely on the flows
	// that have no business with it. `*[]Constant` is a pointer so that
	// clearing serializes as `[]` rather than vanishing through omitempty, and
	// omitempty does not drop a non-nil pointer to an empty slice.
	switch {
	case constantsMutable && (len(config.Constants) > 0 || len(stored.Constants) > 0):
		request.Constants = lo.ToPtr(toAPIConstants(config.Constants))
	case !constantsMutable && !reflect.DeepEqual(config.Constants, stored.Constants):
		return nil, errors.New("connection update: constants are immutable on a JSON mapper connection to a Customer.io destination, and the backend creates no new connection of that kind; revert the change, or replace the connection with one that sets destination_config.object")
	}
	// Omitting syncSettings keeps whatever the server stored, so dropping
	// nondefault settings has to be spelled out as the defaults a fresh create
	// would have filled in.
	if config.SyncSettings != nil || stored.SyncSettings != nil {
		request.SyncSettings = toAPISyncSettings(config.SyncSettings, stored.SyncSettings)
	}
	return request, nil
}

// usesJSONMapper rules out the two flows the config itself marks: an object
// for object mapping, destination_config for a destination-specific flow. The
// visual mapper v2 flow carries no marker, so a true result does not prove the
// JSON mapper; the connection semantic rule refuses constants on that flow.
func usesJSONMapper(config ConfigSpec) bool {
	return config.Object == nil && config.DestinationConfig == nil
}

// toResourceData is the lifecycle's state output: the remote identifiers only. The
// config and the enabled flag stay on the state input the syncer keeps.
func toResourceData(conn *retlClient.RETLConnection) *resources.ResourceData {
	return &resources.ResourceData{
		IDKey:            conn.ID,
		SourceIDKey:      conn.SourceID,
		DestinationIDKey: conn.DestinationID,
	}
}

// checkImmutableUnchanged guards the fields the PUT body cannot carry. A
// difference in any of them would apply nothing and re-diff on every apply —
// exactly the drift these conversions exist to prevent — so it is reported
// instead, with the remedy the UI imposes too: delete and recreate the
// connection.
func checkImmutableUnchanged(config, stored ConfigSpec) error {
	switch {
	case config.SyncBehaviour != stored.SyncBehaviour:
		return fmt.Errorf("connection update: sync_behaviour is immutable (%q -> %q); delete and recreate the connection to apply it", stored.SyncBehaviour, config.SyncBehaviour)
	case config.CursorColumn != stored.CursorColumn:
		return fmt.Errorf("connection update: cursor_column is immutable (%q -> %q); delete and recreate the connection to apply it", stored.CursorColumn, config.CursorColumn)
	case !reflect.DeepEqual(config.Object, stored.Object):
		return fmt.Errorf("connection update: object is immutable (%q -> %q); delete and recreate the connection to apply it", lo.FromPtr(stored.Object), lo.FromPtr(config.Object))
	case !reflect.DeepEqual(config.Event, stored.Event):
		return errors.New("connection update: event is immutable; delete and recreate the connection to apply it")
	case !reflect.DeepEqual(config.DestinationConfig, stored.DestinationConfig):
		return errors.New("connection update: destination_config is immutable; delete and recreate the connection to apply it")
	}
	return nil
}

// configFromRemote turns an API connection back into the config that produces
// it.
//
// It assumes the response satisfies the supported flow contracts, and that is
// what makes the conversion lossless. The backend combines identifiers with
// mappings when it stores a connection and reconstructs them on read: a JSON
// mapper mapping aimed at user_id or anonymous_id reappears as an identifier,
// and an object mapping one aimed at user_id or context.externalId[0].id is
// consumed as a synthetic identifier and vanishes from the user mappings. Those
// targets are therefore forbidden in user mappings — the connection semantic
// rule validates it — and nothing here moves or drops entries to paper over
// one. Destination and source eligibility is checked before this runs.
//
// The destination's API type and the row's shape decide how destinationConfig
// reads, as RunsDestinationSpecificFlow decides: a destination-specific flow
// decodes it into destination_config, and any other connection must not carry
// one. A Customer.io row with neither destinationConfig nor object is a legacy
// JSON mapper connection and converts like one on any other destination.
//
// What it refuses, all wrapping ErrUnrepresentableConfig so a caller can skip
// the row with errors.Is, are shapes the spec has no way to express: a
// destinationConfig on a destination without its own flow, or one that does
// not decode for the destination that has one, no identifiers at all, the
// object mapping flow carrying constants or an event, the destination-specific
// flow carrying an object, constants, an event or a cursor column, and —
// checked on the rebuilt spec — the mapping shapes a re-apply would not
// reproduce. The connection semantic rule
// rejects the same mapping shapes at spec load; they are caught here too
// because a remote row reaches export and import without ever passing through
// the spec rules.
func configFromRemote(conn *retlClient.RETLConnection, apiType string) (ConfigSpec, error) {
	destinationSpecific := RunsDestinationSpecificFlow(apiType, lo.EmptyableToPtr(conn.Object), hasDestinationConfig(conn.DestinationConfig))
	if !destinationSpecific && hasDestinationConfig(conn.DestinationConfig) {
		return ConfigSpec{}, fmt.Errorf("connection %q: destination api type %q has no destination-specific flow, so its destinationConfig has no spec equivalent: %w", conn.ID, apiType, ErrUnrepresentableConfig)
	}
	if len(conn.Identifiers) == 0 {
		return ConfigSpec{}, fmt.Errorf("connection %q: no identifiers: %w", conn.ID, ErrUnrepresentableConfig)
	}

	config := ConfigSpec{
		SyncBehaviour: string(conn.SyncBehaviour),
		Schedule:      fromAPISchedule(conn.Schedule),
		Identifiers:   fromAPIMappings(conn.Identifiers),
		Mappings:      fromAPIMappings(conn.Mappings),
		Constants:     fromAPIConstants(conn.Constants),
		Event:         fromAPIEvent(conn.Event),
		CursorColumn:  conn.CursorColumn,
		SyncSettings:  fromAPISyncSettings(conn.SyncSettings),
	}
	// A JSON mapper connection has no object at all, and the API sends the
	// field empty rather than absent; the spec has to omit it entirely for the
	// two to compare equal.
	if conn.Object != "" {
		config.Object = lo.ToPtr(conn.Object)
	}
	if destinationSpecific {
		destinationConfig, err := fromAPIDestinationConfig(apiType, conn.DestinationConfig)
		if err != nil {
			return ConfigSpec{}, fmt.Errorf("connection %q: %w: %w", conn.ID, err, ErrUnrepresentableConfig)
		}
		config.DestinationConfig = destinationConfig
	}

	// Checked after normalization so an empty constants list reads as absent,
	// and on the same rule the create path uses — a spec this rejects on the
	// way out must not be emitted on the way in.
	normalized := normalizeConfig(config)
	if err := checkFlowFields(normalized); err != nil {
		return ConfigSpec{}, fmt.Errorf("connection %q: %w: %w", conn.ID, err, ErrUnrepresentableConfig)
	}
	return normalized, nil
}

// apiDestinationConfig is the wire shape of destinationConfig on both
// destination-specific flows. Each destination's schema allows only its own
// field (additionalProperties false), so the decode in
// fromAPIDestinationConfig reads one per API type rather than this union.
type apiDestinationConfig struct {
	AudienceID *int    `json:"audienceId,omitempty"`
	Object     *string `json:"object,omitempty"`
}

// toAPIDestinationConfig renders destination_config as the API's
// destinationConfig. It sends whatever the spec set: which field fits which
// destination is checked against the destination's API type by
// checkDestinationConfigFits, which reads this output back.
func toAPIDestinationConfig(config *DestinationConfigSpec) (json.RawMessage, error) {
	encoded, err := json.Marshal(apiDestinationConfig{AudienceID: config.AudienceID, Object: config.Object})
	if err != nil {
		return nil, fmt.Errorf("encoding destination config: %w", err)
	}
	return encoded, nil
}

var objectNameRegexp = regexp.MustCompile(objectNamePattern)

// fromAPIDestinationConfig decodes destinationConfig for a destination-specific
// API type into the spec's destination_config. It refuses anything the spec
// could not reproduce: a missing or null payload, a field the destination's
// schema does not allow, a missing or out-of-range value.
func fromAPIDestinationConfig(apiType string, raw json.RawMessage) (*DestinationConfigSpec, error) {
	if len(raw) == 0 {
		return nil, errors.New("destinationConfig is missing")
	}

	switch apiType {
	case CustomerIOAudienceAPIType:
		var payload struct {
			AudienceID *int `json:"audienceId"`
		}
		if err := decodeStrict(raw, &payload); err != nil {
			return nil, fmt.Errorf("decoding destinationConfig: %w", err)
		}
		if payload.AudienceID == nil || *payload.AudienceID < 1 {
			return nil, errors.New("destinationConfig.audienceId must be a positive integer")
		}
		return &DestinationConfigSpec{AudienceID: payload.AudienceID}, nil
	case CustomerIOAPIType:
		var payload struct {
			Object *string `json:"object"`
		}
		if err := decodeStrict(raw, &payload); err != nil {
			return nil, fmt.Errorf("decoding destinationConfig: %w", err)
		}
		if payload.Object == nil || !objectNameRegexp.MatchString(*payload.Object) {
			return nil, errors.New("destinationConfig.object must be a nonempty name without leading or trailing whitespace")
		}
		return &DestinationConfigSpec{Object: payload.Object}, nil
	}
	return nil, fmt.Errorf("destination api type %q has no destination-specific flow", apiType)
}

func decodeStrict(raw json.RawMessage, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

// checkDestinationConfigFits refuses a create whose destinationConfig does not
// suit the destination: missing or of the wrong shape on a destination-specific
// flow, present on any other. It runs the same decode the read path does, so
// the CLI cannot create a row it would then refuse to read back.
func checkDestinationConfigFits(apiType string, raw json.RawMessage) error {
	if UsesDestinationSpecificFlow(apiType) {
		if _, err := fromAPIDestinationConfig(apiType, raw); err != nil {
			return fmt.Errorf("destination api type %q runs a destination-specific flow: destination_config: %w", apiType, err)
		}
		return nil
	}
	if hasDestinationConfig(raw) {
		return fmt.Errorf("destination_config is not allowed: destination api type %q has no destination-specific flow", apiType)
	}
	return nil
}

// hasDestinationConfig reports whether a response carries integration-owned
// destination settings. They belong to the destination-specific flow, which
// the spec has no field for, so a connection carrying them cannot round-trip
// and must be refused rather than silently stripped. It reports true for
// anything it cannot prove empty, malformed payloads included.
func hasDestinationConfig(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return false
	}
	var fields map[string]json.RawMessage
	// Only an empty object or null proves the field carries nothing. A scalar,
	// an array or malformed bytes cannot, so they are refused rather than
	// dropped on the assumption that they are empty.
	if err := json.Unmarshal(raw, &fields); err != nil {
		return true
	}
	return len(fields) > 0
}

func toAPISchedule(schedule ScheduleSpec) retlClient.Schedule {
	converted := retlClient.Schedule{
		Type:         retlClient.ScheduleType(schedule.Type),
		EveryMinutes: schedule.EveryMinutes,
	}
	if schedule.CronExpression != "" {
		converted.CronExpression = lo.ToPtr(schedule.CronExpression)
	}
	return converted
}

func fromAPISchedule(schedule retlClient.Schedule) ScheduleSpec {
	return ScheduleSpec{
		Type:           string(schedule.Type),
		EveryMinutes:   schedule.EveryMinutes,
		CronExpression: lo.FromPtr(schedule.CronExpression),
	}
}

// toAPIMappings always returns a non-nil slice: an update that clears mappings
// has to serialize as [], and create's omitempty drops the empty slice anyway.
func toAPIMappings(mappings []MappingSpec) []retlClient.Mapping {
	converted := make([]retlClient.Mapping, len(mappings))
	for i, mapping := range mappings {
		converted[i] = retlClient.Mapping{From: mapping.From, To: mapping.To}
	}
	return converted
}

func fromAPIMappings(mappings []retlClient.Mapping) []MappingSpec {
	if len(mappings) == 0 {
		return nil
	}
	converted := make([]MappingSpec, len(mappings))
	for i, mapping := range mappings {
		converted[i] = MappingSpec{From: mapping.From, To: mapping.To}
	}
	return converted
}

func toAPIConstants(constants []ConstantSpec) []retlClient.Constant {
	converted := make([]retlClient.Constant, len(constants))
	for i, constant := range constants {
		converted[i] = retlClient.Constant{Key: constant.Key, Value: constant.Value}
	}
	return converted
}

func fromAPIConstants(constants []retlClient.Constant) []ConstantSpec {
	if len(constants) == 0 {
		return nil
	}
	converted := make([]ConstantSpec, len(constants))
	for i, constant := range constants {
		converted[i] = ConstantSpec{Key: constant.Key, Value: constant.Value}
	}
	return converted
}

func toAPIEvent(event *EventSpec) *retlClient.Event {
	if event == nil {
		return nil
	}
	return &retlClient.Event{
		Type:       retlClient.EventType(event.Type),
		Name:       event.Name,
		NameColumn: event.NameColumn,
	}
}

func fromAPIEvent(event *retlClient.Event) *EventSpec {
	if event == nil {
		return nil
	}
	return &EventSpec{
		Type:       string(event.Type),
		Name:       event.Name,
		NameColumn: event.NameColumn,
	}
}

// toAPISyncSettings renders the complete settings object the API stores. A nil
// spec is the fully defaulted object — normalizeConfig collapses exactly that
// to nil — so an update that has to state the settings explicitly can pass nil
// to reset them.
func toAPISyncSettings(settings, previous *SyncSettingsSpec) *retlClient.SyncSettings {
	filled := syncSettingsWithDefaults(settings)
	converted := &retlClient.SyncSettings{
		SyncLogsConfig: &retlClient.SyncLogsConfig{
			Enabled:            filled.SyncLogs.Enabled,
			LogRetentionInDays: filled.SyncLogs.RetentionDays,
			SnapshotsToRetain:  filled.SyncLogs.SnapshotsToRetain,
		},
		FailedKeysConfig: &retlClient.FailedKeysConfig{
			EnableFailedKeysRetry: filled.FailedKeys.Retry,
		},
		ErrorDetailsConfig: &retlClient.ErrorDetailsConfig{
			Enabled:         filled.ErrorDetails.Enabled,
			RetentionInDays: filled.ErrorDetails.RetentionDays,
		},
	}

	// A default membership history is left out unless the stored one is not
	// default: the backend fills a missing field with that default on create,
	// and a backend released before this field existed rejects the key, which
	// would break every other connection. An update keeps stored values for
	// fields it omits, so resetting a non-default one has to be sent.
	membership := filled.MembershipHistory
	if !isDefaultMembership(membership) || !isDefaultMembership(syncSettingsWithDefaults(previous).MembershipHistory) {
		converted.MembershipHistoryConfig = &retlClient.MembershipHistoryConfig{
			Enabled:         membership.Enabled,
			RetentionInDays: membership.RetentionDays,
		}
	}
	return converted
}

func isDefaultMembership(membership *MembershipHistorySpec) bool {
	return *membership.Enabled == defaultMembershipHistoryEnabled && membership.RetentionDays == nil
}

func fromAPISyncSettings(settings *retlClient.SyncSettings) *SyncSettingsSpec {
	if settings == nil {
		return nil
	}

	converted := &SyncSettingsSpec{}
	if logs := settings.SyncLogsConfig; logs != nil {
		converted.SyncLogs = &SyncLogsSpec{
			Enabled:           logs.Enabled,
			RetentionDays:     logs.LogRetentionInDays,
			SnapshotsToRetain: logs.SnapshotsToRetain,
		}
	}
	if failed := settings.FailedKeysConfig; failed != nil {
		converted.FailedKeys = &FailedKeysSpec{Retry: failed.EnableFailedKeysRetry}
	}
	if details := settings.ErrorDetailsConfig; details != nil {
		converted.ErrorDetails = &ErrorDetailsSpec{
			Enabled:       details.Enabled,
			RetentionDays: details.RetentionInDays,
		}
	}
	if membership := settings.MembershipHistoryConfig; membership != nil {
		converted.MembershipHistory = &MembershipHistorySpec{
			Enabled:       membership.Enabled,
			RetentionDays: membership.RetentionInDays,
		}
	}
	return converted
}
