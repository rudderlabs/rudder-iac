package definitions

import (
	"fmt"
	"maps"
	"slices"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/common"
)

// Legacy API keys config-backend keeps consistent with connectionMode on every
// write (src/services/connectionMode.util.ts, syncConnectionConfigurationFields).
// The CLI models only connection_mode (DEX-848) and never sends these.
const (
	apiConnectionMode     = "connectionMode"
	apiUseNativeSDK       = "useNativeSDK"
	apiUseNativeSDKToSend = "useNativeSDKToSend"
)

// withLegacyConnectionModes returns api with connectionMode.<sourceType> filled
// in from the legacy useNativeSDK pair for each source type that stores none.
// A destination last written before connectionMode existed carries only the
// pair, and without this the spec would hold no mode, so the next apply would
// drop device mode without a diff saying so.
//
// The mode follows config-backend's deriveConnectionMode, and is kept only when
// the definition supports it for that source type. useNativeSDK false derives
// nothing: it means cloud, which is also what a spec without the entry means.
// An explicit connectionMode always wins. The caller's map is not mutated.
func (d *RegisteredDefinition) withLegacyConnectionModes(api map[string]any) map[string]any {
	native, _ := api[apiUseNativeSDK].(map[string]any)
	if len(native) == 0 {
		return api
	}
	stored, isMap := api[apiConnectionMode].(map[string]any)
	if !isMap && api[apiConnectionMode] != nil {
		return api
	}
	toSend, _ := api[apiUseNativeSDKToSend].(map[string]any)

	apiSourceTypes := common.LocalToAPISourceTypes()
	var derived map[string]any
	for localSourceType, modes := range d.DestinationDefinition.ConnectionModes {
		apiSourceType, ok := apiSourceTypes[localSourceType]
		if !ok {
			continue
		}
		// A stored null or "" is no mode: reading it as explicit would skip the
		// derivation and the next write would drop device mode.
		if explicitMode, _ := stored[apiSourceType].(string); explicitMode != "" {
			continue
		}
		mode := legacyDeviceMode(native[apiSourceType], toSend[apiSourceType])
		if mode == "" || !slices.Contains(modes, mode) {
			continue
		}
		if derived == nil {
			derived = maps.Clone(stored)
			if derived == nil {
				derived = map[string]any{}
			}
		}
		derived[apiSourceType] = mode
	}
	if derived == nil {
		return api
	}
	out := maps.Clone(api)
	out[apiConnectionMode] = derived
	return out
}

// legacyDeviceMode returns the mode a useNativeSDK true means: hybrid when
// useNativeSDKToSend is exactly false, device otherwise. Anything but true
// returns "".
func legacyDeviceMode(useNativeSDK, useNativeSDKToSend any) string {
	if on, _ := useNativeSDK.(bool); !on {
		return ""
	}
	if send, ok := useNativeSDKToSend.(bool); ok && !send {
		return "hybrid"
	}
	return "device"
}

// DroppedNativeSDKEffect describes what a write that drops the legacy
// useNativeSDK entry for apiSourceType changes, when the write sends no
// connectionMode for that source type to rederive it from; "" when it changes
// nothing. config-backend's shouldIncludeDestinationForSourceConfig reads
// useNativeSDK first and, with neither it nor a connectionMode, includes the
// destination in the SDK config only for a device-only source type. So:
//   - true is lost unless a connection_mode keeps it. withLegacyConnectionModes
//     derives one whenever the definition supports the mode, so a true
//     reaching here names a mode it does not.
//   - false changes nothing unless the source type is device-only, where the
//     destination then joins the SDK config.
func (d *RegisteredDefinition) DroppedNativeSDKEffect(apiSourceType string, useNativeSDK, useNativeSDKToSend any) string {
	on, isBool := useNativeSDK.(bool)
	if !isBool {
		return "(value)"
	}
	localSourceType := apiSourceType
	for local, api := range common.LocalToAPISourceTypes() {
		if api == apiSourceType {
			localSourceType = local
			break
		}
	}
	if on {
		mode := legacyDeviceMode(on, useNativeSDKToSend)
		if slices.Contains(d.DestinationDefinition.ConnectionModes[localSourceType], mode) {
			return fmt.Sprintf("true (%s mode, which this write does not carry over for %s)", mode, localSourceType)
		}
		return fmt.Sprintf("true (%s mode, which this destination does not support for %s)", mode, localSourceType)
	}
	if slices.Equal(d.DestinationDefinition.ConnectionModes[localSourceType], []string{"device"}) {
		return fmt.Sprintf("false (without it the SDK config includes this destination: %s supports device mode only)", localSourceType)
	}
	return ""
}
