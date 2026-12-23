package connection

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
)

// jsonMapperConfig is the smallest config the JSON mapper flow accepts; tests
// tweak the one field they are about and leave the rest alone.
func jsonMapperConfig() ConfigSpec {
	return ConfigSpec{
		SyncBehaviour: "upsert",
		Schedule:      ScheduleSpec{Type: "basic", EveryMinutes: ptr(30)},
		Identifiers:   []MappingSpec{{From: "id", To: "user_id"}},
		Mappings:      []MappingSpec{{From: "email", To: "traits.email"}},
	}
}

// visualMapperV2Config is the smallest config the visual-mapper-v2 flow
// accepts. It carries no object, because a vdm-next destination names its
// target in its own destination config rather than an object, and mirror is the
// one flow a spec can declare it on.
func visualMapperV2Config() ConfigSpec {
	return ConfigSpec{
		SyncBehaviour: "mirror",
		Schedule:      ScheduleSpec{Type: "basic", EveryMinutes: ptr(1440)},
		Identifiers:   []MappingSpec{{From: "id", To: "user_id"}},
		Mappings:      []MappingSpec{{From: "email", To: "traits.email"}},
	}
}

// objectMappingConfig is the smallest config the object mapping flow accepts:
// exactly one identifier and an object, and no constants or event.
func objectMappingConfig() ConfigSpec {
	return ConfigSpec{
		SyncBehaviour: "upsert",
		Schedule:      ScheduleSpec{Type: "manual"},
		Identifiers:   []MappingSpec{{From: "id", To: "user_id"}},
		Object:        ptr("Contact"),
	}
}

// completeSettings is the object the backend stores for a connection that
// changes one setting: the rest are filled in with their defaults.
func completeSettings(enabled bool, retention, snapshots int, retry bool) *SyncSettingsSpec {
	return &SyncSettingsSpec{
		SyncLogs:          &SyncLogsSpec{Enabled: ptr(enabled), RetentionDays: ptr(retention), SnapshotsToRetain: ptr(snapshots)},
		FailedKeys:        &FailedKeysSpec{Retry: ptr(retry)},
		ErrorDetails:      &ErrorDetailsSpec{Enabled: ptr(false), RetentionDays: ptr(30)},
		MembershipHistory: &MembershipHistorySpec{Enabled: ptr(false)},
	}
}

func TestCanonicalConfig(t *testing.T) {
	t.Parallel()

	emptyLists := jsonMapperConfig()
	emptyLists.Mappings = []MappingSpec{}
	emptyLists.Constants = []ConstantSpec{}

	omittedLists := jsonMapperConfig()
	omittedLists.Mappings = nil

	partialSettings := jsonMapperConfig()
	partialSettings.SyncSettings = &SyncSettingsSpec{SyncLogs: &SyncLogsSpec{RetentionDays: ptr(90)}}

	filledSettings := jsonMapperConfig()
	filledSettings.SyncSettings = &SyncSettingsSpec{SyncLogs: &SyncLogsSpec{Enabled: ptr(true), RetentionDays: ptr(90), SnapshotsToRetain: ptr(5)}}

	explicitZeroes := jsonMapperConfig()
	explicitZeroes.SyncSettings = &SyncSettingsSpec{
		SyncLogs:   &SyncLogsSpec{Enabled: ptr(false), SnapshotsToRetain: ptr(0)},
		FailedKeys: &FailedKeysSpec{Retry: ptr(false)},
	}

	filledZeroes := jsonMapperConfig()
	filledZeroes.SyncSettings = &SyncSettingsSpec{
		SyncLogs:   &SyncLogsSpec{Enabled: ptr(false), RetentionDays: ptr(30), SnapshotsToRetain: ptr(0)},
		FailedKeys: &FailedKeysSpec{Retry: ptr(false)},
	}

	defaultSettings := jsonMapperConfig()
	defaultSettings.SyncSettings = completeSettings(true, 30, 5, true)

	restatedDefault := jsonMapperConfig()
	restatedDefault.SyncSettings = &SyncSettingsSpec{SyncLogs: &SyncLogsSpec{Enabled: ptr(true)}}

	restatedDefaultFilled := jsonMapperConfig()
	restatedDefaultFilled.SyncSettings = &SyncSettingsSpec{SyncLogs: &SyncLogsSpec{Enabled: ptr(true), RetentionDays: ptr(30), SnapshotsToRetain: ptr(5)}}

	emptySettings := jsonMapperConfig()
	emptySettings.SyncSettings = &SyncSettingsSpec{}

	emptyObject := objectMappingConfig()
	emptyObject.Object = ptr("")

	withEvent := jsonMapperConfig()
	withEvent.Event = &EventSpec{Type: "track", NameColumn: "event_name"}

	tests := []struct {
		name   string
		config ConfigSpec
		want   ConfigSpec
	}{
		{name: "empty mappings and constants collapse to omission", config: emptyLists, want: omittedLists},
		{name: "a partial section is filled out field by field, and a section the spec omits stays unmanaged", config: partialSettings, want: filledSettings},
		{name: "an explicit false or zero is a setting, not an omission", config: explicitZeroes, want: filledZeroes},
		{name: "explicit defaults stay a managed value, not an omission", config: defaultSettings, want: defaultSettings},
		{name: "a section that only restates defaults stays managed", config: restatedDefault, want: restatedDefaultFilled},
		{name: "an empty settings block manages nothing", config: emptySettings, want: emptySettings},
		{name: "an explicitly empty object is left for validation to reject", config: emptyObject, want: emptyObject},
		{name: "an omitted event stays omitted", config: jsonMapperConfig(), want: jsonMapperConfig()},
		{name: "a supplied event is preserved as written", config: withEvent, want: withEvent},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.want, normalizeConfig(tc.config))
		})
	}
}

// The config a handler hands over is owned by the spec loader, which keeps
// using it after the graph is built; normalizing must not reach into it.
func TestCanonicalConfigLeavesTheCallerCopyAlone(t *testing.T) {
	t.Parallel()

	build := func() ConfigSpec {
		config := jsonMapperConfig()
		config.Constants = []ConstantSpec{}
		config.SyncSettings = &SyncSettingsSpec{SyncLogs: &SyncLogsSpec{RetentionDays: ptr(90)}}
		return config
	}

	config := build()
	normalizeConfig(config)
	assert.Equal(t, build(), config)
}

func TestConfigToData(t *testing.T) {
	t.Parallel()

	config := jsonMapperConfig()
	config.Constants = []ConstantSpec{{Key: "source", Value: "warehouse"}}
	config.Event = &EventSpec{Type: "track", Name: "signup"}
	config.CursorColumn = "updated_at"
	config.SyncSettings = &SyncSettingsSpec{SyncLogs: &SyncLogsSpec{Enabled: ptr(false), SnapshotsToRetain: ptr(0)}}

	data, err := configToMap(config)
	require.NoError(t, err)

	// Every number is float64 and every key snake_case, whichever path built
	// the config — that is what keeps a spec and its remote state comparable.
	// An explicit false or zero has to survive omitempty on the way out.
	assert.Equal(t, map[string]any{
		"sync_behaviour": "upsert",
		"schedule":       map[string]any{"type": "basic", "every_minutes": float64(30)},
		"identifiers":    []any{map[string]any{"from": "id", "to": "user_id"}},
		"mappings":       []any{map[string]any{"from": "email", "to": "traits.email"}},
		"constants":      []any{map[string]any{"key": "source", "value": "warehouse"}},
		"event":          map[string]any{"type": "track", "name": "signup"},
		"cursor_column":  "updated_at",
		"sync_settings": map[string]any{
			"sync_logs": map[string]any{"enabled": false, "retention_days": float64(30), "snapshots_to_retain": float64(0)},
		},
	}, data)
}

func TestConfigToDataOmitsAbsentOptionals(t *testing.T) {
	t.Parallel()

	config := jsonMapperConfig()
	config.Schedule = ScheduleSpec{Type: "manual"}
	config.Constants = []ConstantSpec{}

	data, err := configToMap(config)
	require.NoError(t, err)

	assert.Equal(t, map[string]any{
		"sync_behaviour": "upsert",
		"schedule":       map[string]any{"type": "manual"},
		"identifiers":    []any{map[string]any{"from": "id", "to": "user_id"}},
		"mappings":       []any{map[string]any{"from": "email", "to": "traits.email"}},
	}, data)
}

func TestConfigDataRoundTrip(t *testing.T) {
	t.Parallel()

	config := jsonMapperConfig()
	config.Schedule = ScheduleSpec{Type: "cron", CronExpression: "0 * * * *"}
	config.Object = ptr("Contact")
	config.CursorColumn = "updated_at"
	config.SyncSettings = &SyncSettingsSpec{FailedKeys: &FailedKeysSpec{Retry: ptr(false)}}

	data, err := configToMap(config)
	require.NoError(t, err)

	decoded, err := configFromMap(data)
	require.NoError(t, err)
	assert.Equal(t, normalizeConfig(config), decoded)
}

func TestConfigFromDataErrors(t *testing.T) {
	t.Parallel()

	t.Run("a missing config is not a map", func(t *testing.T) {
		t.Parallel()

		_, err := configFromMap(nil)
		assert.ErrorContains(t, err, "expected a map, got <nil>")
	})

	t.Run("a value of the wrong shape is reported, not dropped", func(t *testing.T) {
		t.Parallel()

		_, err := configFromMap(map[string]any{"schedule": "every minute"})
		assert.ErrorContains(t, err, "decoding connection config data")
	})

	t.Run("a key the spec does not know is reported, not dropped", func(t *testing.T) {
		t.Parallel()

		_, err := configFromMap(map[string]any{"sync_behaviour": "upsert", "destination_config": map[string]any{"audience_id": "aud-1"}})
		assert.ErrorContains(t, err, "decoding connection config data")
	})

	t.Run("a value that cannot be encoded is reported", func(t *testing.T) {
		t.Parallel()

		_, err := configFromMap(map[string]any{"cursor_column": make(chan int)})
		assert.ErrorContains(t, err, "encoding connection config data")
	})
}

// The backend fills errorDetailsConfig and membershipHistoryConfig into every
// stored settings object, and stamps server-managed fields on the latter. A
// spec that omits them has to read the same as that response, or every apply
// would plan an update.
func TestServerDefaultedSyncSettingsCollapse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		response string
	}{
		{
			name: "current backend, every section defaulted",
			response: `{
				"syncLogsConfig": {"enabled": true, "logRetentionInDays": 30, "snapshotsToRetain": 5},
				"failedKeysConfig": {"enableFailedKeysRetry": true},
				"errorDetailsConfig": {"enabled": false, "retentionInDays": 30},
				"membershipHistoryConfig": {"enabled": false, "retentionInDays": null, "enabledAt": "2026-01-01T00:00:00Z"}
			}`,
		},
		{
			name: "connection stored before the two sections existed",
			response: `{
				"syncLogsConfig": {"enabled": true, "logRetentionInDays": 30, "snapshotsToRetain": 5},
				"failedKeysConfig": {"enableFailedKeysRetry": true}
			}`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var settings retlClient.SyncSettings
			require.NoError(t, json.Unmarshal([]byte(tc.response), &settings))
			assert.Nil(t, collapseDefaultSyncSettings(fromAPISyncSettings(&settings)))
		})
	}
}

// toAPISyncSettings never sends a default membership history, so a connection
// stored without the section never gains one. A spec that spells the default
// out, as an import does, must not plan an update on every apply.
func TestDefaultMembershipHistoryMatchesAnAbsentRemoteSection(t *testing.T) {
	t.Parallel()

	var (
		absent    = &SyncSettingsSpec{FailedKeys: &FailedKeysSpec{Retry: ptr(false)}}
		isDefault = &SyncSettingsSpec{MembershipHistory: &MembershipHistorySpec{Enabled: ptr(false)}}
		changed   = &SyncSettingsSpec{MembershipHistory: &MembershipHistorySpec{RetentionDays: ptr(90)}}
	)

	assert.Equal(t, normalizeSyncSettings(isDefault), normalizeSyncSettings(managedSyncSettings(isDefault, absent)))
	assert.NotEqual(t, normalizeSyncSettings(changed), normalizeSyncSettings(managedSyncSettings(changed, absent)))
}

// What the spec sets for the two sections survives the trip to the API and
// back unchanged, so a non-default setting does not re-diff either.
func TestErrorDetailsAndMembershipHistoryRoundTrip(t *testing.T) {
	t.Parallel()

	spec := &SyncSettingsSpec{
		ErrorDetails:      &ErrorDetailsSpec{Enabled: ptr(true), RetentionDays: ptr(7)},
		MembershipHistory: &MembershipHistorySpec{RetentionDays: ptr(90)},
	}

	wire := toAPISyncSettings(spec, nil)
	assert.Equal(t, &retlClient.ErrorDetailsConfig{Enabled: ptr(true), RetentionInDays: ptr(7)}, wire.ErrorDetailsConfig)
	assert.Equal(t, &retlClient.MembershipHistoryConfig{Enabled: ptr(false), RetentionInDays: ptr(90)}, wire.MembershipHistoryConfig)

	encoded, err := json.Marshal(wire)
	require.NoError(t, err)
	var echoed retlClient.SyncSettings
	require.NoError(t, json.Unmarshal(encoded, &echoed))
	assert.Equal(t, normalizeSyncSettings(spec), normalizeSyncSettings(fromAPISyncSettings(&echoed)))
}

// An update that leaves membershipHistoryConfig.retentionInDays out keeps the
// stored value, so dropping retention_days from a membership_history section
// the spec still names has to send an explicit null to get "forever" back.
func TestMembershipHistoryForeverIsAnExplicitNull(t *testing.T) {
	t.Parallel()

	encoded, err := json.Marshal(toAPISyncSettings(&SyncSettingsSpec{
		MembershipHistory: &MembershipHistorySpec{},
	}, &SyncSettingsSpec{MembershipHistory: &MembershipHistorySpec{RetentionDays: ptr(90)}}).MembershipHistoryConfig)
	require.NoError(t, err)
	assert.JSONEq(t, `{"enabled": false, "retentionInDays": null}`, string(encoded))
}

// readBack is what configFromRemote makes of a connection that stores the
// config as written: normalized, with settings nobody changed read as omitted.
func readBack(config ConfigSpec) ConfigSpec {
	normalized := normalizeConfig(config)
	normalized.SyncSettings = collapseDefaultSyncSettings(normalized.SyncSettings)
	return normalized
}
