package connection

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
)

// audienceConfig is the smallest config the Customer.io Audience flow accepts:
// mirror, exactly one identifier and the audience under destination_config.
func audienceConfig() ConfigSpec {
	return ConfigSpec{
		SyncBehaviour:     "mirror",
		Schedule:          ScheduleSpec{Type: "manual"},
		Identifiers:       []MappingSpec{{From: "email", To: "email"}},
		Mappings:          []MappingSpec{{From: "plan", To: "plan"}},
		DestinationConfig: &DestinationConfigSpec{AudienceID: ptr(12345)},
	}
}

// customerIOConfig is a Customer.io connection naming its object under
// destination_config.
func customerIOConfig() ConfigSpec {
	return ConfigSpec{
		SyncBehaviour:     "upsert",
		Schedule:          ScheduleSpec{Type: "basic", EveryMinutes: ptr(30)},
		Identifiers:       []MappingSpec{{From: "id", To: "id"}, {From: "email", To: "email"}},
		Mappings:          []MappingSpec{{From: "first_name", To: "first_name"}},
		DestinationConfig: &DestinationConfigSpec{Object: ptr("person")},
	}
}

func withChange(config ConfigSpec, change func(*ConfigSpec)) ConfigSpec {
	change(&config)
	return config
}

// requestKeys lists the top-level JSON keys a request body carries, which is
// what the API's per-flow allow-list judges.
func requestKeys(t *testing.T, request any) []string {
	t.Helper()

	encoded, err := json.Marshal(request)
	require.NoError(t, err)
	var body map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &body))
	return lo.Keys(body)
}

func TestToCreateRequestDestinationSpecific(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		config   ConfigSpec
		want     *retlClient.CreateRETLConnectionRequest
		wantKeys []string
	}{
		{
			name:   "customer.io audience",
			config: audienceConfig(),
			want: &retlClient.CreateRETLConnectionRequest{
				SourceID:          "src-1",
				DestinationID:     "dst-1",
				Enabled:           ptr(true),
				Schedule:          retlClient.Schedule{Type: retlClient.ScheduleTypeManual},
				SyncBehaviour:     ptr(retlClient.SyncBehaviourMirror),
				Identifiers:       []retlClient.Mapping{{From: "email", To: "email"}},
				Mappings:          []retlClient.Mapping{{From: "plan", To: "plan"}},
				DestinationConfig: json.RawMessage(`{"audienceId":12345}`),
			},
			wantKeys: []string{"sourceId", "destinationId", "enabled", "schedule", "syncBehaviour", "identifiers", "mappings", "destinationConfig"},
		},
		{
			name: "customer.io without mappings and with sync settings",
			config: withChange(customerIOConfig(), func(c *ConfigSpec) {
				c.Mappings = nil
				c.SyncSettings = &SyncSettingsSpec{FailedKeys: &FailedKeysSpec{Retry: ptr(false)}}
			}),
			want: &retlClient.CreateRETLConnectionRequest{
				SourceID:      "src-1",
				DestinationID: "dst-1",
				Enabled:       ptr(true),
				Schedule:      retlClient.Schedule{Type: retlClient.ScheduleTypeBasic, EveryMinutes: ptr(30)},
				SyncBehaviour: ptr(retlClient.SyncBehaviourUpsert),
				Identifiers:   []retlClient.Mapping{{From: "id", To: "id"}, {From: "email", To: "email"}},
				Mappings:      []retlClient.Mapping{},
				SyncSettings: &retlClient.SyncSettings{
					SyncLogsConfig:          &retlClient.SyncLogsConfig{Enabled: ptr(true), LogRetentionInDays: ptr(30), SnapshotsToRetain: ptr(5)},
					FailedKeysConfig:        &retlClient.FailedKeysConfig{EnableFailedKeysRetry: ptr(false)},
					ErrorDetailsConfig:      &retlClient.ErrorDetailsConfig{Enabled: ptr(false), RetentionInDays: ptr(30)},
					MembershipHistoryConfig: &retlClient.MembershipHistoryConfig{Enabled: ptr(false)},
				},
				DestinationConfig: json.RawMessage(`{"object":"person"}`),
			},
			// Empty mappings are omitted: the flow treats them as optional.
			wantKeys: []string{"sourceId", "destinationId", "enabled", "schedule", "syncBehaviour", "identifiers", "syncSettings", "destinationConfig"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			request, err := toCreateRequest(graphData(t, tc.config))
			require.NoError(t, err)
			assert.Equal(t, tc.want, request)
			// event, constants and a top-level object are a 400 on this flow.
			assert.ElementsMatch(t, tc.wantKeys, requestKeys(t, request))
		})
	}
}

// The API refuses these fields on the destination-specific flow, and the CLI
// refuses a cursor column there; the create must not be sent.
func TestToCreateRequestRefusesGenericFieldsOnDestinationSpecificFlow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		config  ConfigSpec
		wantErr string
	}{
		{
			name:    "a top-level object",
			config:  withChange(customerIOConfig(), func(c *ConfigSpec) { c.Object = ptr("person") }),
			wantErr: "connection create: object is not supported with a destination-specific flow; set destination_config instead",
		},
		{
			name:    "constants",
			config:  withChange(audienceConfig(), func(c *ConfigSpec) { c.Constants = []ConstantSpec{{Key: "k", Value: "v"}} }),
			wantErr: "connection create: constants are not supported with a destination-specific flow",
		},
		{
			name:    "an event",
			config:  withChange(audienceConfig(), func(c *ConfigSpec) { c.Event = &EventSpec{Type: "identify"} }),
			wantErr: "connection create: event is not supported with a destination-specific flow",
		},
		{
			name: "a cursor column",
			config: withChange(customerIOConfig(), func(c *ConfigSpec) {
				c.CursorColumn = "updated_at"
			}),
			wantErr: "connection create: cursor_column is not supported with a destination-specific flow",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := toCreateRequest(graphData(t, tc.config))
			assert.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestToUpdateRequestDestinationSpecific(t *testing.T) {
	t.Parallel()

	t.Run("sends only the mutable fields", func(t *testing.T) {
		t.Parallel()

		desired := withChange(audienceConfig(), func(c *ConfigSpec) {
			c.Schedule = ScheduleSpec{Type: "basic", EveryMinutes: ptr(60)}
			c.Identifiers = []MappingSpec{{From: "user_email", To: "email"}}
		})

		request, err := toUpdateRequest(graphData(t, desired), stateData(t, audienceConfig()), true)
		require.NoError(t, err)

		assert.Equal(t, &retlClient.UpdateRETLConnectionRequest{
			Enabled:     ptr(true),
			Schedule:    retlClient.Schedule{Type: retlClient.ScheduleTypeBasic, EveryMinutes: ptr(60)},
			Identifiers: []retlClient.Mapping{{From: "user_email", To: "email"}},
			Mappings:    &[]retlClient.Mapping{{From: "plan", To: "plan"}},
		}, request)
		// Any other key, unchanged ones included, is a validation/immutable-field 400.
		assert.ElementsMatch(t, []string{"enabled", "schedule", "identifiers", "mappings"}, requestKeys(t, request))
	})

	t.Run("clears mappings with an empty list", func(t *testing.T) {
		t.Parallel()

		desired := withChange(customerIOConfig(), func(c *ConfigSpec) { c.Mappings = nil })

		request, err := toUpdateRequest(graphData(t, desired), stateData(t, customerIOConfig()), true)
		require.NoError(t, err)

		assert.Equal(t, &retlClient.UpdateRETLConnectionRequest{
			Enabled:     ptr(true),
			Schedule:    retlClient.Schedule{Type: retlClient.ScheduleTypeBasic, EveryMinutes: ptr(30)},
			Identifiers: []retlClient.Mapping{{From: "id", To: "id"}, {From: "email", To: "email"}},
			Mappings:    &[]retlClient.Mapping{},
		}, request)
	})

	tests := []struct {
		name    string
		stored  ConfigSpec
		desired ConfigSpec
		wantErr string
	}{
		{
			name:    "an audience change",
			stored:  audienceConfig(),
			desired: withChange(audienceConfig(), func(c *ConfigSpec) { c.DestinationConfig = &DestinationConfigSpec{AudienceID: ptr(7)} }),
			wantErr: "connection update: destination_config is immutable; delete and recreate the connection to apply it",
		},
		{
			name:    "an object change",
			stored:  customerIOConfig(),
			desired: withChange(customerIOConfig(), func(c *ConfigSpec) { c.DestinationConfig = &DestinationConfigSpec{Object: ptr("event")} }),
			wantErr: "connection update: destination_config is immutable; delete and recreate the connection to apply it",
		},
		{
			name:    "a sync behaviour change",
			stored:  customerIOConfig(),
			desired: withChange(customerIOConfig(), func(c *ConfigSpec) { c.SyncBehaviour = "mirror" }),
			wantErr: `connection update: sync_behaviour is immutable ("upsert" -> "mirror"); delete and recreate the connection to apply it`,
		},
	}
	for _, tc := range tests {
		t.Run("refuses "+tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := toUpdateRequest(graphData(t, tc.desired), stateData(t, tc.stored), true)
			assert.EqualError(t, err, tc.wantErr)
		})
	}
}

func TestCheckImmutableChangesDestinationConfig(t *testing.T) {
	t.Parallel()

	stored := graphData(t, audienceConfig())
	desired := graphData(t, withChange(audienceConfig(), func(c *ConfigSpec) {
		c.DestinationConfig = &DestinationConfigSpec{AudienceID: ptr(99)}
	}))

	err := CheckImmutableChanges(planDiff(t, stored, desired))
	assert.EqualError(t, err, "cannot update rETL connection config that is immutable:\n  retl-connection:sf-to-amp: connection update: destination_config is immutable; delete and recreate the connection to apply it")

	// Identifiers and mappings are mutable on this flow.
	mutable := graphData(t, withChange(audienceConfig(), func(c *ConfigSpec) {
		c.Identifiers = []MappingSpec{{From: "other", To: "email"}}
		c.Mappings = nil
	}))
	assert.NoError(t, CheckImmutableChanges(planDiff(t, stored, mutable)))
}

func TestFromAPIDestinationConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		apiType string
		raw     string
		want    *DestinationConfigSpec
		wantErr string
	}{
		{name: "an audience", apiType: CustomerIOAudienceAPIType, raw: `{"audienceId": 12}`, want: &DestinationConfigSpec{AudienceID: ptr(12)}},
		{name: "an object", apiType: CustomerIOAPIType, raw: `{"object": "person"}`, want: &DestinationConfigSpec{Object: ptr("person")}},
		// The webapp loads objects from Customer.io, so any name is accepted.
		{name: "a custom object", apiType: CustomerIOAPIType, raw: `{"object": "company"}`, want: &DestinationConfigSpec{Object: ptr("company")}},
		{name: "a missing payload", apiType: CustomerIOAudienceAPIType, raw: ``, wantErr: "destinationConfig is missing"},
		{name: "a null payload", apiType: CustomerIOAudienceAPIType, raw: `null`, wantErr: "destinationConfig.audienceId must be a positive integer"},
		{name: "an empty audience payload", apiType: CustomerIOAudienceAPIType, raw: `{}`, wantErr: "destinationConfig.audienceId must be a positive integer"},
		{name: "a zero audience", apiType: CustomerIOAudienceAPIType, raw: `{"audienceId": 0}`, wantErr: "destinationConfig.audienceId must be a positive integer"},
		{name: "a negative audience", apiType: CustomerIOAudienceAPIType, raw: `{"audienceId": -3}`, wantErr: "destinationConfig.audienceId must be a positive integer"},
		{name: "a string audience", apiType: CustomerIOAudienceAPIType, raw: `{"audienceId": "12"}`, wantErr: "decoding destinationConfig: json: cannot unmarshal string into Go struct field .audienceId of type int"},
		{name: "a fractional audience", apiType: CustomerIOAudienceAPIType, raw: `{"audienceId": 1.5}`, wantErr: "decoding destinationConfig: json: cannot unmarshal number 1.5 into Go struct field .audienceId of type int"},
		{name: "an object on the audience", apiType: CustomerIOAudienceAPIType, raw: `{"audienceId": 12, "object": "person"}`, wantErr: `decoding destinationConfig: json: unknown field "object"`},
		{name: "an audience on customer.io", apiType: CustomerIOAPIType, raw: `{"audienceId": 12}`, wantErr: `decoding destinationConfig: json: unknown field "audienceId"`},
		{name: "a missing object", apiType: CustomerIOAPIType, raw: `{}`, wantErr: "destinationConfig.object must be a nonempty name without leading or trailing whitespace"},
		{name: "an empty object", apiType: CustomerIOAPIType, raw: `{"object": ""}`, wantErr: "destinationConfig.object must be a nonempty name without leading or trailing whitespace"},
		{name: "a padded object", apiType: CustomerIOAPIType, raw: `{"object": " person"}`, wantErr: "destinationConfig.object must be a nonempty name without leading or trailing whitespace"},
		{name: "a scalar payload", apiType: CustomerIOAPIType, raw: `"person"`, wantErr: "decoding destinationConfig: json: cannot unmarshal string into Go value of type struct { Object *string \"json:\\\"object\\\"\" }"},
		{name: "a generic destination", apiType: "WEBHOOK", raw: `{"object": "person"}`, wantErr: `destination api type "WEBHOOK" has no destination-specific flow`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := fromAPIDestinationConfig(tc.apiType, json.RawMessage(tc.raw))
			if tc.wantErr != "" {
				assert.EqualError(t, err, tc.wantErr)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestCheckDestinationConfigFits(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		apiType string
		raw     string
		wantErr string
	}{
		{name: "an audience on customer.io audience", apiType: CustomerIOAudienceAPIType, raw: `{"audienceId":1}`},
		{name: "an object on customer.io", apiType: CustomerIOAPIType, raw: `{"object":"person"}`},
		{name: "nothing on a generic destination", apiType: "WEBHOOK"},
		{
			name:    "nothing on customer.io audience",
			apiType: CustomerIOAudienceAPIType,
			wantErr: `destination api type "CUSTOMERIO_AUDIENCE" runs a destination-specific flow: destination_config: destinationConfig is missing`,
		},
		{
			name:    "an object on customer.io audience",
			apiType: CustomerIOAudienceAPIType,
			raw:     `{"object":"person"}`,
			wantErr: `destination api type "CUSTOMERIO_AUDIENCE" runs a destination-specific flow: destination_config: decoding destinationConfig: json: unknown field "object"`,
		},
		{
			name:    "an audience on a generic destination",
			apiType: "WEBHOOK",
			raw:     `{"audienceId":1}`,
			wantErr: `destination_config is not allowed: destination api type "WEBHOOK" has no destination-specific flow`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := checkDestinationConfigFits(tc.apiType, json.RawMessage(tc.raw))
			if tc.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.EqualError(t, err, tc.wantErr)
		})
	}
}

// audienceRow is what GET returns for an audience connection: syncSettings
// fully materialised, mappings absent when empty, destinationConfig exactly
// the audience.
func audienceRow() *retlClient.RETLConnection {
	return &retlClient.RETLConnection{
		ID:                "conn-1",
		SyncBehaviour:     retlClient.SyncBehaviourMirror,
		Schedule:          retlClient.Schedule{Type: retlClient.ScheduleTypeManual},
		Identifiers:       []retlClient.Mapping{{From: "email", To: "email"}},
		Mappings:          []retlClient.Mapping{{From: "plan", To: "plan"}},
		SyncSettings:      mergedSyncSettings(nil),
		DestinationConfig: json.RawMessage(`{"audienceId":12345}`),
	}
}

func TestConfigFromRemoteDestinationSpecific(t *testing.T) {
	t.Parallel()

	t.Run("decodes an audience", func(t *testing.T) {
		t.Parallel()

		config, err := configFromRemote(audienceRow(), CustomerIOAudienceAPIType)
		require.NoError(t, err)
		assert.Equal(t, audienceConfig(), config)
	})

	t.Run("decodes an object", func(t *testing.T) {
		t.Parallel()

		row := audienceRow()
		row.SyncBehaviour = retlClient.SyncBehaviourUpsert
		row.Mappings = nil
		row.DestinationConfig = json.RawMessage(`{"object":"event"}`)

		config, err := configFromRemote(row, CustomerIOAPIType)
		require.NoError(t, err)
		assert.Equal(t, ConfigSpec{
			SyncBehaviour:     "upsert",
			Schedule:          ScheduleSpec{Type: "manual"},
			Identifiers:       []MappingSpec{{From: "email", To: "email"}},
			DestinationConfig: &DestinationConfigSpec{Object: ptr("event")},
		}, config)
	})

	tests := []struct {
		name    string
		apiType string
		change  func(*retlClient.RETLConnection)
		wantErr string
	}{
		{
			name:    "no destinationConfig",
			apiType: CustomerIOAudienceAPIType,
			change:  func(c *retlClient.RETLConnection) { c.DestinationConfig = nil },
			wantErr: `connection "conn-1": destinationConfig is missing`,
		},
		{
			name:    "a null destinationConfig",
			apiType: CustomerIOAudienceAPIType,
			change:  func(c *retlClient.RETLConnection) { c.DestinationConfig = json.RawMessage(`null`) },
			wantErr: `connection "conn-1": destinationConfig.audienceId must be a positive integer`,
		},
		{
			name:    "the other destination's shape",
			apiType: CustomerIOAPIType,
			wantErr: `connection "conn-1": decoding destinationConfig: json: unknown field "audienceId"`,
		},
		{
			name:    "no identifiers",
			apiType: CustomerIOAudienceAPIType,
			change:  func(c *retlClient.RETLConnection) { c.Identifiers = nil },
			wantErr: `connection "conn-1": no identifiers`,
		},
		{
			name:    "a top-level object",
			apiType: CustomerIOAudienceAPIType,
			change:  func(c *retlClient.RETLConnection) { c.Object = "person" },
			wantErr: `connection "conn-1": object is not supported with a destination-specific flow; set destination_config instead`,
		},
		{
			name:    "constants",
			apiType: CustomerIOAudienceAPIType,
			change:  func(c *retlClient.RETLConnection) { c.Constants = []retlClient.Constant{{Key: "k", Value: "v"}} },
			wantErr: `connection "conn-1": constants are not supported with a destination-specific flow`,
		},
		{
			name:    "an event",
			apiType: CustomerIOAudienceAPIType,
			change:  func(c *retlClient.RETLConnection) { c.Event = &retlClient.Event{Type: retlClient.EventTypeIdentify} },
			wantErr: `connection "conn-1": event is not supported with a destination-specific flow`,
		},
		{
			name:    "a cursor column",
			apiType: CustomerIOAudienceAPIType,
			change:  func(c *retlClient.RETLConnection) { c.CursorColumn = "updated_at" },
			wantErr: `connection "conn-1": cursor_column is not supported with a destination-specific flow`,
		},
	}
	for _, tc := range tests {
		t.Run("refuses "+tc.name, func(t *testing.T) {
			t.Parallel()

			row := audienceRow()
			if tc.change != nil {
				tc.change(row)
			}
			_, err := configFromRemote(row, tc.apiType)
			assert.ErrorContains(t, err, tc.wantErr)
			assert.ErrorIs(t, err, ErrUnrepresentableConfig)
		})
	}
}

// The invariant the conversions exist for, on this flow: what the spec creates
// and later updates reads back as the same spec.
func TestDestinationSpecificRoundTrip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		apiType string
		config  ConfigSpec
		updated ConfigSpec
	}{
		{
			name:    "customer.io audience",
			apiType: CustomerIOAudienceAPIType,
			config:  audienceConfig(),
			updated: withChange(audienceConfig(), func(c *ConfigSpec) { c.Mappings = nil }),
		},
		{
			name:    "customer.io",
			apiType: CustomerIOAPIType,
			config:  customerIOConfig(),
			updated: withChange(customerIOConfig(), func(c *ConfigSpec) {
				c.Identifiers = []MappingSpec{{From: "id", To: "id"}}
				c.SyncSettings = &SyncSettingsSpec{SyncLogs: &SyncLogsSpec{RetentionDays: ptr(7)}}
			}),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			request, err := toCreateRequest(graphData(t, tc.config))
			require.NoError(t, err)
			created := backendResponse(request)
			remote, err := configFromRemote(created, tc.apiType)
			require.NoError(t, err)
			assert.Equal(t, normalizeConfig(tc.config), remote)

			update, err := toUpdateRequest(graphData(t, tc.updated), stateData(t, remote), true)
			require.NoError(t, err)
			remote, err = configFromRemote(backendUpdate(created, update), tc.apiType)
			require.NoError(t, err)
			assert.Equal(t, normalizeConfig(tc.updated), remote)
		})
	}
}

// destinationSpecificData is a graph entry wired to one of the Customer.io
// fixtures in remoteDestinations.
func destinationSpecificData(t *testing.T, destinationID string, config ConfigSpec) resources.ResourceData {
	t.Helper()

	data := graphData(t, config)
	data[DestinationKey] = destinationID
	return data
}

func TestCreateDestinationSpecific(t *testing.T) {
	t.Parallel()

	t.Run("creates an audience connection", func(t *testing.T) {
		t.Parallel()

		mock := lifecycleClient()
		output, err := lifecycleHandler(t, mock).Create(t.Context(), localID, destinationSpecificData(t, "dst-specific", audienceConfig()))
		require.NoError(t, err)

		assert.Equal(t, []retlClient.CreateRETLConnectionRequest{{
			SourceID:          "src-1",
			DestinationID:     "dst-specific",
			Enabled:           ptr(true),
			ExternalID:        localID,
			Schedule:          retlClient.Schedule{Type: retlClient.ScheduleTypeManual},
			SyncBehaviour:     ptr(retlClient.SyncBehaviourMirror),
			Identifiers:       []retlClient.Mapping{{From: "email", To: "email"}},
			Mappings:          []retlClient.Mapping{{From: "plan", To: "plan"}},
			DestinationConfig: json.RawMessage(`{"audienceId":12345}`),
		}}, mock.CreateCalls)
		assert.Equal(t, &resources.ResourceData{IDKey: "conn-remote-1", SourceIDKey: "src-1", DestinationIDKey: "dst-specific"}, output)
	})

	t.Run("creates a customer.io connection", func(t *testing.T) {
		t.Parallel()

		mock := lifecycleClient()
		_, err := lifecycleHandler(t, mock).Create(t.Context(), localID, destinationSpecificData(t, "dst-customerio", customerIOConfig()))
		require.NoError(t, err)

		require.Len(t, mock.CreateCalls, 1)
		assert.Equal(t, json.RawMessage(`{"object":"person"}`), mock.CreateCalls[0].DestinationConfig)
	})

	tests := []struct {
		name          string
		destinationID string
		config        ConfigSpec
		wantErr       string
	}{
		{
			name:          "no destination_config on customer.io audience",
			destinationID: "dst-specific",
			config:        withChange(audienceConfig(), func(c *ConfigSpec) { c.DestinationConfig = nil }),
			wantErr:       `vetting rETL connection "users-to-webhook": destination api type "CUSTOMERIO_AUDIENCE" runs a destination-specific flow: destination_config: destinationConfig is missing`,
		},
		{
			name:          "an object on customer.io audience",
			destinationID: "dst-specific",
			config:        withChange(audienceConfig(), func(c *ConfigSpec) { c.DestinationConfig = &DestinationConfigSpec{Object: ptr("person")} }),
			wantErr:       `vetting rETL connection "users-to-webhook": destination api type "CUSTOMERIO_AUDIENCE" runs a destination-specific flow: destination_config: decoding destinationConfig: json: unknown field "object"`,
		},
		{
			name:          "an audience on customer.io",
			destinationID: "dst-customerio",
			config:        audienceConfig(),
			wantErr:       `vetting rETL connection "users-to-webhook": destination api type "CUSTOMERIO" runs a destination-specific flow: destination_config: decoding destinationConfig: json: unknown field "audienceId"`,
		},
		{
			name:          "destination_config on a generic destination",
			destinationID: "dst-1",
			config:        withChange(jsonMapperConfig(), func(c *ConfigSpec) { c.DestinationConfig = &DestinationConfigSpec{AudienceID: ptr(1)} }),
			wantErr:       `vetting rETL connection "users-to-webhook": destination_config is not allowed: destination api type "HTTP" has no destination-specific flow`,
		},
	}
	for _, tc := range tests {
		t.Run("refuses "+tc.name, func(t *testing.T) {
			t.Parallel()

			mock := lifecycleClient()
			_, err := lifecycleHandler(t, mock).Create(t.Context(), localID, destinationSpecificData(t, tc.destinationID, tc.config))
			assert.EqualError(t, err, tc.wantErr)
			assert.Empty(t, mock.CreateCalls)
		})
	}
}

func TestUpdateDestinationSpecific(t *testing.T) {
	t.Parallel()

	state := stateData(t, customerIOConfig())
	state[DestinationIDKey] = "dst-customerio"

	t.Run("a mutable change is a single put", func(t *testing.T) {
		t.Parallel()

		var sent *retlClient.UpdateRETLConnectionRequest
		mock := lifecycleClient()
		mock.UpdateFunc = func(id string, req *retlClient.UpdateRETLConnectionRequest) (*retlClient.RETLConnection, error) {
			sent = req
			return &retlClient.RETLConnection{ID: id, SourceID: "src-1", DestinationID: "dst-customerio"}, nil
		}
		desired := destinationSpecificData(t, "dst-customerio", withChange(customerIOConfig(), func(c *ConfigSpec) {
			c.Schedule = ScheduleSpec{Type: "manual"}
		}))

		output, err := lifecycleHandler(t, mock).Update(t.Context(), localID, desired, state)
		require.NoError(t, err)

		assert.Equal(t, []string{"conn-remote-1"}, mock.UpdateCalls)
		assert.Equal(t, &retlClient.UpdateRETLConnectionRequest{
			Enabled:     ptr(true),
			Schedule:    retlClient.Schedule{Type: retlClient.ScheduleTypeManual},
			Identifiers: []retlClient.Mapping{{From: "id", To: "id"}, {From: "email", To: "email"}},
			Mappings:    &[]retlClient.Mapping{{From: "first_name", To: "first_name"}},
		}, sent)
		assert.Equal(t, &resources.ResourceData{IDKey: "conn-remote-1", SourceIDKey: "src-1", DestinationIDKey: "dst-customerio"}, output)
	})

	t.Run("an object change is refused without touching the api", func(t *testing.T) {
		t.Parallel()

		mock := lifecycleClient()
		desired := destinationSpecificData(t, "dst-customerio", withChange(customerIOConfig(), func(c *ConfigSpec) {
			c.DestinationConfig = &DestinationConfigSpec{Object: ptr("event")}
		}))

		_, err := lifecycleHandler(t, mock).Update(t.Context(), localID, desired, state)
		assert.EqualError(t, err, `connection "users-to-webhook": connection update: destination_config is immutable; delete and recreate the connection to apply it`)
		assert.Empty(t, mock.UpdateCalls)
	})
}

func TestRemoteDestinationSpecific(t *testing.T) {
	t.Parallel()

	audience := *audienceRow()
	audience.ID, audience.ExternalID, audience.SourceID, audience.DestinationID = "conn-audience", "users-to-audience", "src-1", "dst-specific"
	audience.Enabled = true

	object := audience
	object.ID, object.ExternalID, object.DestinationID = "conn-object", "users-to-customerio", "dst-customerio"
	object.SyncBehaviour = retlClient.SyncBehaviourUpsert
	object.DestinationConfig = json.RawMessage(`{"object":"person"}`)

	missing := audience
	missing.ID, missing.ExternalID = "conn-missing", "missing"
	missing.DestinationConfig = nil

	t.Run("loads the managed rows it can express", func(t *testing.T) {
		t.Parallel()

		collection, err := remoteHandler(remoteClient([]retlClient.RETLConnection{audience, object, missing}), t).LoadResourcesFromRemote(t.Context())
		require.NoError(t, err)

		assert.Equal(t, map[string]*resources.RemoteResource{
			"conn-audience": {ID: "conn-audience", ExternalID: "users-to-audience", Data: eligibleRemote(t, audience)},
			"conn-object":   {ID: "conn-object", ExternalID: "users-to-customerio", Data: eligibleRemote(t, object)},
		}, collection.GetAll(ResourceType))
		assert.Equal(t, audienceConfig(), eligibleRemote(t, audience).Config)
	})

	t.Run("imports an unchanged row by claiming it", func(t *testing.T) {
		t.Parallel()

		row := audience
		row.ExternalID = ""
		mock := importClient(row)

		result, err := remoteHandler(mock, t).Import(t.Context(), localID, destinationSpecificData(t, "dst-specific", audienceConfig()), "conn-audience")
		require.NoError(t, err)

		assert.Empty(t, mock.UpdateCalls)
		assert.Empty(t, mock.CreateCalls)
		assert.Equal(t, []retlClient.SetRETLConnectionExternalIDRequest{{ID: "conn-audience", ExternalID: localID}}, mock.SetExternalIDCalls)
		assert.Equal(t, &resources.ResourceData{IDKey: "conn-audience", SourceIDKey: "src-1", DestinationIDKey: "dst-specific"}, result)
	})

	t.Run("refuses to import a different audience", func(t *testing.T) {
		t.Parallel()

		row := audience
		row.ExternalID = ""
		mock := importClient(row)
		desired := destinationSpecificData(t, "dst-specific", withChange(audienceConfig(), func(c *ConfigSpec) {
			c.DestinationConfig = &DestinationConfigSpec{AudienceID: ptr(1)}
		}))

		_, err := remoteHandler(mock, t).Import(t.Context(), localID, desired, "conn-audience")
		assert.ErrorContains(t, err, "destination_config is immutable")
		assert.Empty(t, mock.UpdateCalls)
		assert.Empty(t, mock.SetExternalIDCalls)
	})
}

// An unmanaged Customer.io row is an import candidate, so the sync behaviour
// gate main added for the visual mapper v2 flow sees it. Both Customer.io
// destinations run mirror, and Customer.io Audience runs nothing else, so the
// gate has to let mirror through on this flow or every audience row is
// skipped at import.
func TestDestinationSpecificMirrorRowSurvivesImport(t *testing.T) {
	t.Parallel()

	conn := syncBehaviourRow("conn-mirror-cio", "dst-1", retlClient.SyncBehaviourMirror, "")
	require.NoError(t, syncBehaviourRepresentable(conn, "snowflake", []string{"mirror"}, FlowDestinationSpecific))
	require.NoError(t, syncBehaviourRepresentable(conn, "snowflake", []string{"upsert", "mirror"}, FlowDestinationSpecific))

	accepted, known := AcceptedSyncBehaviours("snowflake", []string{"upsert", "mirror"}, FlowDestinationSpecific)
	assert.True(t, known)
	assert.Equal(t, []string{"upsert", "mirror"}, accepted)
}
