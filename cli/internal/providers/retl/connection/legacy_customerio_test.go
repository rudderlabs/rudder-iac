package connection

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/specs"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/sqlmodel"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/syncer/differ"
)

// legacyCustomerIORow is a JSON mapper connection to a Customer.io destination
// as config-backend stores it for connections made before the
// destination-specific flow: no destinationConfig, no object, an event,
// constants and identifiers folded back out of the stored mappings.
func legacyCustomerIORow() retlClient.RETLConnection {
	return retlClient.RETLConnection{
		ID:            "conn-legacy",
		SourceID:      "src-1",
		DestinationID: "dst-customerio",
		Enabled:       true,
		SyncBehaviour: retlClient.SyncBehaviourUpsert,
		Schedule:      retlClient.Schedule{Type: retlClient.ScheduleTypeBasic, EveryMinutes: lo.ToPtr(60)},
		Identifiers:   []retlClient.Mapping{{From: "id", To: UserIDTarget}},
		Mappings:      []retlClient.Mapping{{From: "email", To: "traits.email"}},
		Constants:     []retlClient.Constant{{Key: "traits.source", Value: "warehouse"}},
		Event:         &retlClient.Event{Type: retlClient.EventTypeIdentify},
		CursorColumn:  "updated_at",
		SyncSettings:  mergedSyncSettings(nil),
	}
}

// legacyCustomerIOConfig is the spec legacyCustomerIORow reads back as.
func legacyCustomerIOConfig() ConfigSpec {
	return ConfigSpec{
		SyncBehaviour: "upsert",
		Schedule:      ScheduleSpec{Type: "basic", EveryMinutes: ptr(60)},
		Identifiers:   []MappingSpec{{From: "id", To: UserIDTarget}},
		Mappings:      []MappingSpec{{From: "email", To: "traits.email"}},
		Constants:     []ConstantSpec{{Key: "traits.source", Value: "warehouse"}},
		Event:         &EventSpec{Type: "identify"},
		CursorColumn:  "updated_at",
	}
}

func legacyState(t *testing.T, config ConfigSpec) resources.ResourceData {
	t.Helper()

	state := stateData(t, config)
	state[IDKey] = "conn-legacy"
	state[DestinationIDKey] = "dst-customerio"
	return state
}

func TestConfigFromRemoteLegacyCustomerIO(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		apiType string
		change  func(*retlClient.RETLConnection)
		want    ConfigSpec
		wantErr string
	}{
		{
			name:    "a customer.io row without destinationConfig reads as the json mapper",
			apiType: CustomerIOAPIType,
			want:    legacyCustomerIOConfig(),
		},
		{
			// Only an empty object or null proves destinationConfig carries
			// nothing, so either one is the legacy shape too.
			name:    "an empty destinationConfig is no destinationConfig",
			apiType: CustomerIOAPIType,
			change:  func(c *retlClient.RETLConnection) { c.DestinationConfig = json.RawMessage(`{}`) },
			want:    legacyCustomerIOConfig(),
		},
		{
			name:    "a customer.io audience row without destinationConfig stays unrepresentable",
			apiType: CustomerIOAudienceAPIType,
			wantErr: `connection "conn-legacy": destinationConfig is missing`,
		},
		{
			// An object without destinationConfig matches neither shape the
			// backend reads on Customer.io.
			name:    "a customer.io row with an object and no destinationConfig",
			apiType: CustomerIOAPIType,
			change:  func(c *retlClient.RETLConnection) { c.Object = "person" },
			wantErr: `connection "conn-legacy": destinationConfig is missing`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			row := legacyCustomerIORow()
			if tc.change != nil {
				tc.change(&row)
			}
			config, err := configFromRemote(&row, tc.apiType)
			if tc.wantErr != "" {
				assert.ErrorContains(t, err, tc.wantErr)
				assert.ErrorIs(t, err, ErrUnrepresentableConfig)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, config)
		})
	}
}

// A legacy connection read back after an update has to equal the spec that
// produced the update, or every apply re-diffs it.
func TestLegacyCustomerIORoundTrip(t *testing.T) {
	t.Parallel()

	row := legacyCustomerIORow()
	remote, err := configFromRemote(&row, CustomerIOAPIType)
	require.NoError(t, err)

	updated := withChange(remote, func(c *ConfigSpec) {
		c.Schedule = ScheduleSpec{Type: "cron", CronExpression: "0 * * * *"}
		c.Mappings = append(c.Mappings, MappingSpec{From: "plan", To: "traits.plan"})
		c.SyncSettings = &SyncSettingsSpec{SyncLogs: &SyncLogsSpec{RetentionDays: ptr(7)}}
	})
	request, err := toUpdateRequest(graphData(t, updated), stateData(t, remote))
	require.NoError(t, err)

	reread, err := configFromRemote(backendUpdate(&row, request), CustomerIOAPIType)
	require.NoError(t, err)
	assert.Equal(t, normalizeConfig(updated), reread)
}

func TestRemoteLegacyCustomerIO(t *testing.T) {
	t.Parallel()

	managed := legacyCustomerIORow()
	managed.ExternalID = "users-to-customerio"

	unmanaged := legacyCustomerIORow()

	// Customer.io Audience has no legacy shape: its JSON mapper row is skipped.
	audience := legacyCustomerIORow()
	audience.ID, audience.ExternalID, audience.DestinationID = "conn-audience", "users-to-audience", "dst-specific"

	t.Run("loads a managed legacy row", func(t *testing.T) {
		t.Parallel()

		collection, err := remoteHandler(remoteClient([]retlClient.RETLConnection{managed, audience}), t).LoadResourcesFromRemote(t.Context())
		require.NoError(t, err)

		assert.Equal(t, map[string]*resources.RemoteResource{
			"conn-legacy": {ID: "conn-legacy", ExternalID: "users-to-customerio", Data: eligibleRemote(t, managed)},
		}, collection.GetAll(ResourceType))
		assert.Equal(t, legacyCustomerIOConfig(), eligibleRemote(t, managed).Config)
	})

	t.Run("maps a managed legacy row to state as its spec", func(t *testing.T) {
		t.Parallel()

		handler := remoteHandler(remoteClient([]retlClient.RETLConnection{managed}), t)
		collection, err := handler.LoadResourcesFromRemote(t.Context())
		require.NoError(t, err)
		// MapRemoteToState resolves the endpoints out of the collection, which
		// the source and destination providers fill in a real run.
		collection.Set(sqlmodel.ResourceType, map[string]*resources.RemoteResource{"src-1": {ID: "src-1", ExternalID: "users"}})
		collection.Set(destination.DestinationResourceType, map[string]*resources.RemoteResource{"dst-customerio": {ID: "dst-customerio", ExternalID: "customerio"}})
		s, err := handler.MapRemoteToState(collection)
		require.NoError(t, err)

		config, err := configToMap(legacyCustomerIOConfig())
		require.NoError(t, err)
		require.Contains(t, s.Resources, "retl-connection:users-to-customerio")
		assert.Equal(t, map[string]any{
			SourceKey:      &resources.PropertyRef{URN: "retl-source-sql-model:users", Property: "id"},
			DestinationKey: &resources.PropertyRef{URN: "destination:customerio", Property: "id"},
			EnabledKey:     true,
			ConfigKey:      config,
		}, s.Resources["retl-connection:users-to-customerio"].Input)
	})

	t.Run("lists an unmanaged legacy row as importable", func(t *testing.T) {
		t.Parallel()

		collection, err := remoteHandler(remoteClient([]retlClient.RETLConnection{unmanaged}), t).LoadImportable(t.Context(), &mockNamer{})
		require.NoError(t, err)

		assert.Equal(t, map[string]*resources.RemoteResource{
			"conn-legacy": {
				ID:         "conn-legacy",
				ExternalID: "users-to-customer-io-people",
				Reference:  "#retl-connections:users-to-customer-io-people",
				Data:       eligibleRemote(t, unmanaged),
			},
		}, collection.GetAll(ResourceType))
	})

	t.Run("exports a legacy row as a json mapper spec", func(t *testing.T) {
		t.Parallel()

		importable := &resources.RemoteResource{
			ID:         "conn-legacy",
			ExternalID: "users-to-customerio",
			Data:       eligibleRemote(t, unmanaged),
		}
		entities, _, err := remoteHandler(remoteClient(), t).FormatForExport(
			connectionCollection(importable),
			&mockNamer{},
			&mockResolver{refs: map[string]string{
				sqlmodel.ResourceType + "/src-1":                        "#retl-source-sql-model:users",
				destination.DestinationResourceType + "/dst-customerio": "#destination:customerio",
			}},
		)
		require.NoError(t, err)

		config, err := configToMap(legacyCustomerIOConfig())
		require.NoError(t, err)
		require.Len(t, entities, 1)
		assert.Equal(t, []map[string]any{{
			"id":          "users-to-customerio",
			"source":      "#retl-source-sql-model:users",
			"destination": "#destination:customerio",
			"enabled":     true,
			"config":      config,
		}}, entities[0].Content.(*specs.Spec).Spec[ConnectionsKey])
	})

	// The exported spec applied as is: no update, only the claim.
	t.Run("imports the exported spec without an update", func(t *testing.T) {
		t.Parallel()

		mock := importClient(unmanaged)
		result, err := remoteHandler(mock, t).Import(t.Context(), localID, legacyData(t, legacyCustomerIOConfig()), "conn-legacy")
		require.NoError(t, err)

		assert.Empty(t, mock.UpdateCalls)
		assert.Empty(t, mock.CreateCalls)
		assert.Equal(t, []retlClient.SetRETLConnectionExternalIDRequest{{ID: "conn-legacy", ExternalID: localID}}, mock.SetExternalIDCalls)
		assert.Equal(t, &resources.ResourceData{IDKey: "conn-legacy", SourceIDKey: "src-1", DestinationIDKey: "dst-customerio"}, result)
	})

	t.Run("imports with a schedule change as one put", func(t *testing.T) {
		t.Parallel()

		var sent *retlClient.UpdateRETLConnectionRequest
		mock := importClient(unmanaged)
		mock.UpdateFunc = func(id string, req *retlClient.UpdateRETLConnectionRequest) (*retlClient.RETLConnection, error) {
			sent = req
			return &retlClient.RETLConnection{ID: id, SourceID: "src-1", DestinationID: "dst-customerio"}, nil
		}
		desired := legacyData(t, withChange(legacyCustomerIOConfig(), func(c *ConfigSpec) { c.Schedule = ScheduleSpec{Type: "manual"} }))

		_, err := remoteHandler(mock, t).Import(t.Context(), localID, desired, "conn-legacy")
		require.NoError(t, err)

		assert.Equal(t, &retlClient.UpdateRETLConnectionRequest{
			Enabled:     ptr(true),
			Schedule:    retlClient.Schedule{Type: retlClient.ScheduleTypeManual},
			Identifiers: []retlClient.Mapping{{From: "id", To: UserIDTarget}},
			Mappings:    &[]retlClient.Mapping{{From: "email", To: "traits.email"}},
			Constants:   lo.ToPtr(toAPIConstants(legacyCustomerIOConfig().Constants)),
		}, sent)
		assert.Equal(t, []retlClient.SetRETLConnectionExternalIDRequest{{ID: "conn-legacy", ExternalID: localID}}, mock.SetExternalIDCalls)
	})
}

// legacyData is a graph entry wired to the Customer.io destination fixture.
func legacyData(t *testing.T, config ConfigSpec) resources.ResourceData {
	t.Helper()
	return destinationSpecificData(t, "dst-customerio", config)
}

func TestCreateLegacyCustomerIO(t *testing.T) {
	t.Parallel()

	const refusal = `destination api type "CUSTOMERIO": customerio destinations create destination-specific connections only; add destination_config.object (an existing JSON mapper connection to this destination can be imported and updated, not created)`

	t.Run("refuses a new json mapper connection before calling the api", func(t *testing.T) {
		t.Parallel()

		mock := lifecycleClient()
		_, err := lifecycleHandler(t, mock).Create(t.Context(), localID, legacyData(t, legacyCustomerIOConfig()))

		assert.EqualError(t, err, `vetting rETL connection "users-to-webhook": `+refusal)
		assert.Empty(t, mock.CreateCalls)
	})

	// The replacement vets the create before its delete, so a legacy
	// connection moved to another source survives the refusal.
	t.Run("refuses a replacement before deleting the live connection", func(t *testing.T) {
		t.Parallel()

		state := legacyState(t, legacyCustomerIOConfig())
		state[SourceIDKey] = "src-9"

		mock := lifecycleClient()
		_, err := lifecycleHandler(t, mock).Update(t.Context(), localID, legacyData(t, legacyCustomerIOConfig()), state)

		assert.EqualError(t, err, `connection "users-to-webhook": `+refusal)
		assert.Empty(t, mock.DeleteCalls)
		assert.Empty(t, mock.CreateCalls)
	})
}

func TestUpdateLegacyCustomerIO(t *testing.T) {
	t.Parallel()

	t.Run("sends the mutable fields and the stored constants", func(t *testing.T) {
		t.Parallel()

		desired := withChange(legacyCustomerIOConfig(), func(c *ConfigSpec) {
			c.Schedule = ScheduleSpec{Type: "manual"}
			c.Identifiers = []MappingSpec{{From: "id", To: UserIDTarget}, {From: "anon", To: AnonymousIDTarget}}
			c.Mappings = []MappingSpec{{From: "plan", To: "traits.plan"}}
			c.SyncSettings = &SyncSettingsSpec{FailedKeys: &FailedKeysSpec{Retry: ptr(false)}}
		})
		data := legacyData(t, desired)
		data[EnabledKey] = false

		var sent *retlClient.UpdateRETLConnectionRequest
		mock := lifecycleClient()
		mock.UpdateFunc = func(id string, req *retlClient.UpdateRETLConnectionRequest) (*retlClient.RETLConnection, error) {
			sent = req
			return &retlClient.RETLConnection{ID: id, SourceID: "src-1", DestinationID: "dst-customerio"}, nil
		}
		_, err := lifecycleHandler(t, mock).Update(t.Context(), localID, data, legacyState(t, legacyCustomerIOConfig()))
		require.NoError(t, err)

		assert.Equal(t, []string{"conn-legacy"}, mock.UpdateCalls)
		assert.Equal(t, &retlClient.UpdateRETLConnectionRequest{
			Enabled:      ptr(false),
			Schedule:     retlClient.Schedule{Type: retlClient.ScheduleTypeManual},
			Identifiers:  []retlClient.Mapping{{From: "id", To: UserIDTarget}, {From: "anon", To: AnonymousIDTarget}},
			Mappings:     &[]retlClient.Mapping{{From: "plan", To: "traits.plan"}},
			Constants:    lo.ToPtr(toAPIConstants(desired.Constants)),
			SyncSettings: toAPISyncSettings(&SyncSettingsSpec{FailedKeys: &FailedKeysSpec{Retry: ptr(false)}}, nil),
		}, sent)
	})

	t.Run("refuses an immutable change without touching the api", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			change  func(*ConfigSpec)
			wantErr string
		}{
			{
				name:    "event",
				change:  func(c *ConfigSpec) { c.Event = &EventSpec{Type: "track", Name: "Signed Up"} },
				wantErr: `connection "users-to-webhook": connection update: event is immutable; delete and recreate the connection to apply it`,
			},
			{
				name:    "cursor_column",
				change:  func(c *ConfigSpec) { c.CursorColumn = "created_at" },
				wantErr: `connection "users-to-webhook": connection update: cursor_column is immutable ("updated_at" -> "created_at"); delete and recreate the connection to apply it`,
			},
			{
				name:    "sync_behaviour",
				change:  func(c *ConfigSpec) { c.SyncBehaviour = "full" },
				wantErr: `connection "users-to-webhook": connection update: sync_behaviour is immutable ("upsert" -> "full"); delete and recreate the connection to apply it`,
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				mock := lifecycleClient()
				_, err := lifecycleHandler(t, mock).Update(t.Context(), localID,
					legacyData(t, withChange(legacyCustomerIOConfig(), tc.change)), legacyState(t, legacyCustomerIOConfig()))

				assert.EqualError(t, err, tc.wantErr)
				assert.Empty(t, mock.UpdateCalls)
			})
		}
	})

	// The backend picks the flow from the stored row, and a legacy row is a JSON mapper one, so
	// constants are editable there.
	t.Run("sends constants to a legacy connection", func(t *testing.T) {
		t.Parallel()

		var sent *retlClient.UpdateRETLConnectionRequest
		mock := lifecycleClient()
		mock.UpdateFunc = func(id string, req *retlClient.UpdateRETLConnectionRequest) (*retlClient.RETLConnection, error) {
			sent = req
			return &retlClient.RETLConnection{ID: id, SourceID: "src-1", DestinationID: "dst-1"}, nil
		}
		stored := withChange(legacyCustomerIOConfig(), func(c *ConfigSpec) { c.Constants = nil })
		_, err := lifecycleHandler(t, mock).Update(t.Context(), localID, legacyData(t, legacyCustomerIOConfig()), legacyState(t, stored))
		require.NoError(t, err)

		assert.Equal(t, toAPIConstants(legacyCustomerIOConfig().Constants), *sent.Constants)
	})

	// Constants stay mutable on the JSON mapper everywhere else (#1029).
	t.Run("still sends constants to a generic json mapper destination", func(t *testing.T) {
		t.Parallel()

		var sent *retlClient.UpdateRETLConnectionRequest
		mock := lifecycleClient()
		mock.UpdateFunc = func(id string, req *retlClient.UpdateRETLConnectionRequest) (*retlClient.RETLConnection, error) {
			sent = req
			return &retlClient.RETLConnection{ID: id, SourceID: "src-1", DestinationID: "dst-1"}, nil
		}
		stored := withChange(jsonMapperConfig(), func(c *ConfigSpec) { c.Constants = []ConstantSpec{{Key: "k", Value: "v"}} })
		_, err := lifecycleHandler(t, mock).Update(t.Context(), localID, graphData(t, jsonMapperConfig()), stateData(t, stored))
		require.NoError(t, err)

		assert.Equal(t, &[]retlClient.Constant{}, sent.Constants)
	})
}

// The plan-time check holds a legacy connection to the JSON mapper's immutable
// fields. It sees no destination, so the constants refusal is Update's alone.
func TestCheckImmutableChangesLegacyCustomerIO(t *testing.T) {
	t.Parallel()

	stored, err := configToMap(legacyCustomerIOConfig())
	require.NoError(t, err)
	desired, err := configToMap(withChange(legacyCustomerIOConfig(), func(c *ConfigSpec) { c.Event = &EventSpec{Type: "track", Name: "Signed Up"} }))
	require.NoError(t, err)

	err = CheckImmutableChanges(&differ.Diff{UpdatedResources: map[string]differ.ResourceDiff{
		"retl-connection:users-to-customerio": {Diffs: map[string]differ.PropertyDiff{
			ConfigKey: {Property: ConfigKey, SourceValue: stored, TargetValue: desired},
		}},
	}})
	assert.EqualError(t, err, "cannot update rETL connection config that is immutable:\n  retl-connection:users-to-customerio: connection update: event is immutable; delete and recreate the connection to apply it")
}
