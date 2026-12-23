package connection

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/samber/lo"
)

// The sync settings the backend fills in, field by field, for anything a
// request leaves out — DEFAULT_SYNC_SETTINGS in config-backend
// src/modules/retl/api-gateway/connection-config/constants.ts. A create always
// stores the merged object, so a spec that omits a setting and the response
// that echoes the default describe the same connection.
const (
	defaultSyncLogsEnabled           = true
	defaultSyncLogsRetentionDays     = 30
	defaultSnapshotsToRetain         = 5
	defaultFailedKeysRetry           = true
	defaultErrorDetailsEnabled       = false
	defaultErrorDetailsRetentionDays = 30
	// Membership history retention has no numeric default: an absent value
	// means "keep forever", on both sides.
	defaultMembershipHistoryEnabled = false
)

// normalizeConfig rewrites a config into the single form the spec and the API
// response both settle on, so an unchanged connection does not re-diff on
// every apply. It never writes through the pointers or slices it is handed:
// the config it normalizes belongs to the caller.
func normalizeConfig(config ConfigSpec) ConfigSpec {
	// The API drops empty mapping and constant lists from its responses, so a
	// spec that spells one out as [] has to lose it too.
	if len(config.Mappings) == 0 {
		config.Mappings = nil
	}
	if len(config.Constants) == 0 {
		config.Constants = nil
	}
	config.SyncSettings = normalizeSyncSettings(config.SyncSettings)
	// Object stays untouched. An explicitly empty object is a spec error
	// DEX-829 reports, not something to normalize out of sight; and events are
	// preserved as supplied, because the backend invents no event default the
	// spec would have to mirror.
	return config
}

// normalizeSyncSettings mirrors the backend merge inside each section the
// spec names: a missing field takes its default. A section the spec leaves out
// stays nil, because an absent section means "not managed here" and the backend
// keeps whatever is stored for it. Explicit defaults therefore stay explicit.
func normalizeSyncSettings(settings *SyncSettingsSpec) *SyncSettingsSpec {
	if settings == nil {
		return nil
	}

	filled := syncSettingsWithDefaults(settings)
	normalized := &SyncSettingsSpec{}
	if settings.SyncLogs != nil {
		normalized.SyncLogs = filled.SyncLogs
	}
	if settings.FailedKeys != nil {
		normalized.FailedKeys = filled.FailedKeys
	}
	if settings.ErrorDetails != nil {
		normalized.ErrorDetails = filled.ErrorDetails
	}
	if settings.MembershipHistory != nil {
		normalized.MembershipHistory = filled.MembershipHistory
	}
	return normalized
}

// collapseDefaultSyncSettings turns a fully defaulted remote object into nil,
// so an export omits settings nobody changed. Only the read side uses it: in a
// spec an explicit default is a managed value, not an omission.
func collapseDefaultSyncSettings(settings *SyncSettingsSpec) *SyncSettingsSpec {
	if settings == nil {
		return nil
	}
	filled := syncSettingsWithDefaults(settings)
	if *filled.SyncLogs.Enabled == defaultSyncLogsEnabled &&
		*filled.SyncLogs.RetentionDays == defaultSyncLogsRetentionDays &&
		*filled.SyncLogs.SnapshotsToRetain == defaultSnapshotsToRetain &&
		*filled.FailedKeys.Retry == defaultFailedKeysRetry &&
		*filled.ErrorDetails.Enabled == defaultErrorDetailsEnabled &&
		*filled.ErrorDetails.RetentionDays == defaultErrorDetailsRetentionDays &&
		*filled.MembershipHistory.Enabled == defaultMembershipHistoryEnabled &&
		filled.MembershipHistory.RetentionDays == nil {
		return nil
	}
	return filled
}

// managedSyncSettings keeps the remote sections the local spec names. The spec
// is the source of truth only for what it declares: a remote section it does
// not mention (enabled in the web app, say) must neither show as drift nor be
// sent back, so state is built without it.
func managedSyncSettings(local, remote *SyncSettingsSpec) *SyncSettingsSpec {
	if local == nil || remote == nil {
		return nil
	}
	managed := &SyncSettingsSpec{}
	if local.SyncLogs != nil {
		managed.SyncLogs = remote.SyncLogs
	}
	if local.FailedKeys != nil {
		managed.FailedKeys = remote.FailedKeys
	}
	if local.ErrorDetails != nil {
		managed.ErrorDetails = remote.ErrorDetails
	}
	if local.MembershipHistory != nil {
		managed.MembershipHistory = remote.MembershipHistory
		// toAPISyncSettings never sends the default, so a connection stored
		// without this section reads as the default instead of as drift.
		if managed.MembershipHistory == nil {
			managed.MembershipHistory = &MembershipHistorySpec{}
		}
	}
	return managed
}

// syncSettingsWithDefaults applies the backend's field-by-field defaulting to
// every section, named or not. Every field comes back in a fresh pointer, so
// the caller's nested objects are neither shared nor written through.
func syncSettingsWithDefaults(settings *SyncSettingsSpec) *SyncSettingsSpec {
	var (
		logs       SyncLogsSpec
		failed     FailedKeysSpec
		details    ErrorDetailsSpec
		membership MembershipHistorySpec
	)
	if settings != nil {
		if settings.SyncLogs != nil {
			logs = *settings.SyncLogs
		}
		if settings.FailedKeys != nil {
			failed = *settings.FailedKeys
		}
		if settings.ErrorDetails != nil {
			details = *settings.ErrorDetails
		}
		if settings.MembershipHistory != nil {
			membership = *settings.MembershipHistory
		}
	}

	var membershipRetention *int
	if membership.RetentionDays != nil {
		membershipRetention = lo.ToPtr(*membership.RetentionDays)
	}

	return &SyncSettingsSpec{
		SyncLogs: &SyncLogsSpec{
			Enabled:           lo.ToPtr(lo.FromPtrOr(logs.Enabled, defaultSyncLogsEnabled)),
			RetentionDays:     lo.ToPtr(lo.FromPtrOr(logs.RetentionDays, defaultSyncLogsRetentionDays)),
			SnapshotsToRetain: lo.ToPtr(lo.FromPtrOr(logs.SnapshotsToRetain, defaultSnapshotsToRetain)),
		},
		FailedKeys: &FailedKeysSpec{Retry: lo.ToPtr(lo.FromPtrOr(failed.Retry, defaultFailedKeysRetry))},
		ErrorDetails: &ErrorDetailsSpec{
			Enabled:       lo.ToPtr(lo.FromPtrOr(details.Enabled, defaultErrorDetailsEnabled)),
			RetentionDays: lo.ToPtr(lo.FromPtrOr(details.RetentionDays, defaultErrorDetailsRetentionDays)),
		},
		MembershipHistory: &MembershipHistorySpec{
			Enabled:       lo.ToPtr(lo.FromPtrOr(membership.Enabled, defaultMembershipHistoryEnabled)),
			RetentionDays: membershipRetention,
		},
	}
}

// configToMap renders a config as the graph's config map. Going through JSON
// gives the local and the remote path identical maps, and canonicalizing here
// is the single choke point for everything that reaches the graph or state.
func configToMap(config ConfigSpec) (map[string]any, error) {
	encoded, err := json.Marshal(normalizeConfig(config))
	if err != nil {
		return nil, fmt.Errorf("encoding connection config: %w", err)
	}

	var data map[string]any
	if err := json.Unmarshal(encoded, &data); err != nil {
		return nil, fmt.Errorf("decoding connection config: %w", err)
	}
	return data, nil
}

// configFromMap reads back what configToMap wrote. It takes any because the
// value arrives out of a resource data map, where the wrong type is one of the
// malformed inputs it has to report rather than assert on.
func configFromMap(data any) (ConfigSpec, error) {
	raw, ok := data.(map[string]any)
	if !ok {
		return ConfigSpec{}, fmt.Errorf("connection config: expected a map, got %T", data)
	}

	encoded, err := json.Marshal(raw)
	if err != nil {
		return ConfigSpec{}, fmt.Errorf("encoding connection config data: %w", err)
	}

	// A key the spec does not know is state this conversion would drop on the
	// floor, so it is reported instead of silently losing the configuration.
	var config ConfigSpec
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return ConfigSpec{}, fmt.Errorf("decoding connection config data: %w", err)
	}
	return config, nil
}
