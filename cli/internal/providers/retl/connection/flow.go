package connection

import (
	"errors"
	"fmt"
	"slices"
)

// Flow is how a connection maps source rows onto the destination. The spec
// never names one: it follows from the destination and from whether the spec
// sets an object, exactly as the backend derives it.
//
// Classify once, then branch on the result: each flow allows a different set
// of config fields.
type Flow string

const (
	FlowJSONMapper          Flow = "json_mapper"
	FlowObjectMapping       Flow = "object_mapping"
	FlowVisualMapperV2      Flow = "visual_mapper_v2"
	FlowDestinationSpecific Flow = "destination_specific"
)

// The API types of the destinations that drive rETL through their own flow.
const (
	CustomerIOAPIType         = "CUSTOMERIO"
	CustomerIOAudienceAPIType = "CUSTOMERIO_AUDIENCE"
)

// Label is how a flow is named in a diagnostic. The spec never names a flow,
// so an error that mentions one has to mention the one this connection was
// classified as: a visual-mapper-v2 connection told to fix something "with
// object mapping" is pointed at a flow its destination cannot run.
//
// Every diagnostic that names a flow goes through here, so one run never
// renders the same flow two ways. V-R2 runs on all four flows, which is why
// all four arms are reachable; the default is there for a flow added to the
// type without a label, where the raw value still beats an empty string.
func (f Flow) Label() string {
	switch f {
	case FlowJSONMapper:
		return "JSON mapping"
	case FlowObjectMapping:
		return "object mapping"
	case FlowVisualMapperV2:
		return "the visual mapper v2 flow"
	case FlowDestinationSpecific:
		return "the destination-specific flow"
	default:
		return string(f)
	}
}

// UsesDestinationSpecificFlow reports whether a destination drives rETL
// through its own flow rather than the generic ones. The list mirrors the
// config-backend DESTINATION_SPECIFIC_REGISTRY in
// src/modules/retl/api-gateway/connection-config/constants.ts.
func UsesDestinationSpecificFlow(apiType string) bool {
	return slices.Contains([]string{CustomerIOAPIType, CustomerIOAudienceAPIType}, apiType)
}

// legacyJSONMapper reports whether a connection to a destination-specific
// destination is a legacy JSON mapper connection instead. The backend still
// stores and reads such rows for Customer.io: they predate the
// destination-specific flow, carry no destinationConfig and no object, and
// config-backend picks the flow from that stored shape when it reads one. It
// refuses to create a new one (see CheckCreatable). Customer.io Audience has no
// such legacy shape, so it always runs its own flow.
func legacyJSONMapper(apiType string, object *string, hasDestinationConfig bool) bool {
	return apiType == CustomerIOAPIType && object == nil && !hasDestinationConfig
}

// RunsDestinationSpecificFlow reports whether a connection runs its
// destination's own flow: the destination drives rETL that way and the
// connection is not one of its legacy JSON mapper connections.
func RunsDestinationSpecificFlow(apiType string, object *string, hasDestinationConfig bool) bool {
	return UsesDestinationSpecificFlow(apiType) && !legacyJSONMapper(apiType, object, hasDestinationConfig)
}

// ClassifyFlow decides which flow a connection to the given destination runs,
// from the destination's API type and visual mapper support and the config's
// object and destination_config, the same stored shape the backend reads the
// flow from. A destination-specific destination runs its own flow unless the
// connection is a legacy Customer.io JSON mapper connection: no
// destination_config and no object. A top-level object on a destination-specific
// destination still classifies as its own flow, where it is a field that flow
// refuses, so the error points at destination_config. Otherwise an object only
// means object mapping on a destination that supports the visual mapper, and
// any other combination errors instead of guessing.
//
// The classification says what a connection of this shape is, not whether one
// can be created: the backend creates only destination-specific connections on
// Customer.io, and CheckCreatable refuses the legacy shape on create.
//
// The visual-mapper-v2 flow is read off the destination's own
// supportsVisualMapperV2 metadata rather than a list of destination names, so
// a destination that gains the flag upstream needs no change here. It takes
// precedence over object mapping because the two flags are exclusive upstream,
// and it carries no object: a vdm-next destination declares its field set
// through its own config, which is why a sync can mirror on it.
func ClassifyFlow(apiType string, supportsVisualMapper, supportsVisualMapperV2 bool, object *string, hasDestinationConfig bool) (Flow, error) {
	if RunsDestinationSpecificFlow(apiType, object, hasDestinationConfig) {
		return FlowDestinationSpecific, nil
	}
	if legacyJSONMapper(apiType, object, hasDestinationConfig) {
		return FlowJSONMapper, nil
	}
	if supportsVisualMapperV2 {
		if object != nil {
			return "", fmt.Errorf("'object' is not allowed: destination api type %q maps fields through its own destination config, not an object", apiType)
		}
		return FlowVisualMapperV2, nil
	}
	if object == nil {
		return FlowJSONMapper, nil
	}
	if !supportsVisualMapper {
		return "", fmt.Errorf("'object' is not allowed: destination api type %q does not support object mapping", apiType)
	}
	if *object == "" {
		return "", errors.New("'object' must not be empty")
	}
	return FlowObjectMapping, nil
}

// CheckCreatable refuses a create the backend refuses: config-backend routes
// every new connection to a destination-specific destination through that
// destination's own flow, and answers a JSON mapper body with a 400 listing
// the fields that flow does not allow. Legacy JSON mapper connections to
// Customer.io can still be imported and updated, just not created.
func CheckCreatable(apiType string, flow Flow) error {
	if UsesDestinationSpecificFlow(apiType) && flow != FlowDestinationSpecific {
		return fmt.Errorf("destination api type %q: customerio destinations create destination-specific connections only; add destination_config.object (an existing JSON mapper connection to this destination can be imported and updated, not created)", apiType)
	}
	return nil
}
