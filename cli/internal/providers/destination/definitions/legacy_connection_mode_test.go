package definitions_test

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/active_campaign"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/customerio"
)

func registered(t *testing.T, def *definitions.DestinationDefinition) *definitions.RegisteredDefinition {
	t.Helper()
	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(def))
	r, err := registry.Get(def.Type, def.Version)
	require.NoError(t, err)
	return r
}

// TestAPIToLocal_LegacyNativeSDK pins the connection mode APIToLocal derives
// from a legacy useNativeSDK pair when the destination stores no connectionMode
// for that source type. It mirrors config-backend's deriveConnectionMode
// (src/services/connectionMode.util.ts), except that false derives nothing,
// since cloud is what a spec without the entry already means.
// customerio offers web and ios {cloud, device}; active_campaign offers web
// {cloud, device, hybrid}.
func TestAPIToLocal_LegacyNativeSDK(t *testing.T) {
	t.Parallel()

	cio := registered(t, customerio.NewDefinition())
	ac := registered(t, activecampaign.NewDefinition())

	tests := []struct {
		name string
		def  *definitions.RegisteredDefinition
		api  map[string]any
		want map[string]any
	}{
		{
			name: "true derives device",
			def:  cio,
			api:  map[string]any{"useNativeSDK": map[string]any{"web": true}},
			want: map[string]any{"connection_mode": map[string]any{"web": "device"}},
		},
		{
			name: "true with useNativeSDKToSend true derives device",
			def:  cio,
			api:  map[string]any{"useNativeSDK": map[string]any{"web": true}, "useNativeSDKToSend": map[string]any{"web": true}},
			want: map[string]any{"connection_mode": map[string]any{"web": "device"}},
		},
		{
			name: "true with useNativeSDKToSend false derives hybrid",
			def:  ac,
			api:  map[string]any{"useNativeSDK": map[string]any{"web": true}, "useNativeSDKToSend": map[string]any{"web": false}},
			want: map[string]any{"connection_mode": map[string]any{"web": "hybrid"}},
		},
		{
			name: "hybrid the definition does not support derives nothing",
			def:  cio,
			api:  map[string]any{"useNativeSDK": map[string]any{"web": true}, "useNativeSDKToSend": map[string]any{"web": false}},
			want: map[string]any{},
		},
		{
			name: "device the definition does not support for the source type derives nothing",
			def:  cio,
			api:  map[string]any{"useNativeSDK": map[string]any{"androidKotlin": true}},
			want: map[string]any{},
		},
		{
			name: "source type the definition does not connect derives nothing",
			def:  cio,
			api:  map[string]any{"useNativeSDK": map[string]any{"amp": true}},
			want: map[string]any{},
		},
		{
			name: "false derives nothing",
			def:  cio,
			api:  map[string]any{"useNativeSDK": map[string]any{"web": false}},
			want: map[string]any{},
		},
		{
			name: "a non-boolean value derives nothing",
			def:  cio,
			api:  map[string]any{"useNativeSDK": map[string]any{"web": "true"}},
			want: map[string]any{},
		},
		{
			name: "an explicit connectionMode wins",
			def:  cio,
			api: map[string]any{
				"connectionMode": map[string]any{"web": "cloud"},
				"useNativeSDK":   map[string]any{"web": true},
			},
			want: map[string]any{"connection_mode": map[string]any{"web": "cloud"}},
		},
		{
			name: "a stored null connectionMode entry derives like none",
			def:  cio,
			api: map[string]any{
				"connectionMode": map[string]any{"web": nil},
				"useNativeSDK":   map[string]any{"web": true},
			},
			want: map[string]any{"connection_mode": map[string]any{"web": "device"}},
		},
		{
			name: "a stored empty connectionMode entry derives like none",
			def:  cio,
			api: map[string]any{
				"connectionMode": map[string]any{"web": ""},
				"useNativeSDK":   map[string]any{"web": true},
			},
			want: map[string]any{"connection_mode": map[string]any{"web": "device"}},
		},
		{
			name: "each source type is derived on its own",
			def:  cio,
			api: map[string]any{
				"connectionMode": map[string]any{"android": "cloud"},
				"useNativeSDK":   map[string]any{"web": true, "ios": true, "android": true, "flutter": false},
			},
			want: map[string]any{"connection_mode": map[string]any{"web": "device", "ios": "device", "android": "cloud"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			before := cloneDeep(tt.api)

			got, err := tt.def.APIToLocal(tt.api)
			require.NoError(t, err)

			assert.Equal(t, tt.want, got)
			assert.Equal(t, before, tt.api, "the caller's API config is not mutated")
		})
	}
}

// TestAPIToLocal_LegacyNativeSDKRoundTrip pins that the derived spec is stable
// once applied: the backend then stores the mode as connectionMode and rewrites
// the pair to match it, and reading that back yields the same local config.
func TestAPIToLocal_LegacyNativeSDKRoundTrip(t *testing.T) {
	t.Parallel()

	ac := registered(t, activecampaign.NewDefinition())

	for _, stored := range []map[string]any{
		{"useNativeSDK": map[string]any{"web": true}},
		{"useNativeSDK": map[string]any{"web": true}, "useNativeSDKToSend": map[string]any{"web": false}},
	} {
		imported, err := ac.APIToLocal(stored)
		require.NoError(t, err)

		sent, err := ac.LocalToAPI(imported)
		require.NoError(t, err)

		// What config-backend's syncConnectionConfigurationFields stores for the
		// mode the apply sent.
		mode := sent["connectionMode"].(map[string]any)["web"]
		afterApply := maps.Clone(sent)
		afterApply["useNativeSDK"] = map[string]any{"web": true}
		afterApply["useNativeSDKToSend"] = map[string]any{"web": mode == "device"}

		mapped, err := ac.APIToLocal(afterApply)
		require.NoError(t, err)
		assert.Equal(t, imported, mapped)
	}
}

// TestDroppedNativeSDKEffect pins which legacy useNativeSDK entries change
// what the SDK receives when a write drops them with no connectionMode to
// rederive them from. config-backend's shouldIncludeDestinationForSourceConfig
// reads useNativeSDK first and, without it or a connectionMode, includes the
// destination only for a device-only source type.
func TestDroppedNativeSDKEffect(t *testing.T) {
	t.Parallel()

	def := definitions.GA4TestDefinition()
	def.SourceTypes = []string{"web", "android", "ios"}
	def.ConnectionModes = map[string][]string{"web": {"cloud", "device"}, "android": {"device"}, "ios": {"device", "hybrid"}}
	r := registered(t, def)

	tests := []struct {
		name       string
		sourceType string
		native     any
		toSend     any
		want       string
	}{
		{name: "false where cloud is supported changes nothing", sourceType: "web", native: false, want: ""},
		{name: "false where the definition is not device-only changes nothing", sourceType: "ios", native: false, want: ""},
		{name: "false on a source type the definition does not connect changes nothing", sourceType: "amp", native: false, want: ""},
		{
			name: "false on a device-only source type", sourceType: "android", native: false,
			want: "false (without it the SDK config includes this destination: android supports device mode only)",
		},
		{
			name: "true whose device mode is unsupported", sourceType: "amp", native: true,
			want: "true (device mode, which this destination does not support for amp)",
		},
		{
			name: "true whose hybrid mode is unsupported", sourceType: "web", native: true, toSend: false,
			want: "true (hybrid mode, which this destination does not support for web)",
		},
		{
			name: "true whose mode the definition supports is not called unsupported", sourceType: "ios", native: true,
			want: "true (device mode, which this write does not carry over for ios)",
		},
		{name: "a non-boolean value", sourceType: "web", native: "yes", want: "(value)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, r.DroppedNativeSDKEffect(tt.sourceType, tt.native, tt.toSend))
		})
	}
}

func cloneDeep(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	for k, v := range m {
		if inner, ok := v.(map[string]any); ok {
			out[k] = cloneDeep(inner)
			continue
		}
		out[k] = v
	}
	return out
}
