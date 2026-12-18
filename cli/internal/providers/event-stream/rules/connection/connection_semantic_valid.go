package connection

import (
	"fmt"
	"slices"
	"strings"

	prules "github.com/rudderlabs/rudder-iac/cli/internal/provider/rules"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/common"
	esConnection "github.com/rudderlabs/rudder-iac/cli/internal/providers/event-stream/connection"
	esSource "github.com/rudderlabs/rudder-iac/cli/internal/providers/event-stream/source"
	retlConnection "github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/connection"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

// NewConnectionSemanticValidRule validates cross-resource concerns for event
// stream connections: both endpoints exist in the project (V-C1), a
// source–destination pair is connected only once (V-C3), the destination
// definition supports the source's mapped type (V-C4), its config carries the
// fields that type requires to connect (V-C5) and settings for that type
// (V-C8), and the destination is not shared with a rETL source (V-E1).
func NewConnectionSemanticValidRule(registry *definitions.Registry) rules.Rule {
	return prules.NewTypedRule(
		"event-stream/connection/semantic-valid",
		rules.Error,
		"event stream connection endpoints must exist in the project and form a valid, compatible topology",
		rules.Examples{},
		prules.NewSemanticPatternValidator(
			prules.V1VersionPatterns(esConnection.EventStreamConnectionResourceKind),
			func(_ string, _ string, _ map[string]any, spec esConnection.ConnectionsSpec, graph *resources.Graph) []rules.ValidationResult {
				return validateConnectionsSemantic(registry, spec, graph)
			},
		),
	)
}

// NewConnectionEnabledEndpointsRule warns when an enabled connection points
// at a disabled endpoint (V-C7): the API accepts it, but the connection will
// not deliver anything until both endpoints are enabled.
func NewConnectionEnabledEndpointsRule() rules.Rule {
	return prules.NewTypedRule(
		"event-stream/connection/enabled-endpoints-valid",
		rules.Warning,
		"an enabled event stream connection needs both its endpoints enabled to deliver events",
		rules.Examples{},
		prules.NewSemanticPatternValidator(
			prules.V1VersionPatterns(esConnection.EventStreamConnectionResourceKind),
			validateEnabledEndpoints,
		),
	)
}

func validateConnectionsSemantic(
	registry *definitions.Registry,
	spec esConnection.ConnectionsSpec,
	graph *resources.Graph,
) []rules.ValidationResult {
	edges := ProjectConnectionEdges(graph)

	var results []rules.ValidationResult
	for index, c := range spec.Connections {
		endpoints := resolveEndpoints(graph, c)

		results = append(results, validateEndpointsExist(index, endpoints)...)
		if endpoints.sourceRefOK && endpoints.destinationRefOK {
			pair := ConnectionEdge{
				SourceURN:      resources.URN(endpoints.sourceID, esSource.ResourceType),
				DestinationURN: resources.URN(endpoints.destinationID, destination.DestinationResourceType),
			}
			results = append(results, ValidatePairUniqueness(edges, pair, connectionRef(index))...)
		}
		// Sharing a destination is only meaningful for a destination that
		// exists; a dangling ref already carries the V-C1 error above.
		if endpoints.destination != nil {
			results = append(results, validateDestinationHasOnlyEventStreamSources(edges, index, endpoints.destinationID)...)
		}
		if endpoints.source != nil && endpoints.destination != nil {
			results = append(results, validateSourceTypeCompatibility(registry, graph, index, endpoints)...)
		}
	}
	return results
}

// validateEnabledEndpoints (V-C7): a connection marked enabled should have
// both its source and destination enabled — otherwise it will not deliver
// anything. Endpoints that are missing from the graph are the semantic-valid
// rule's concern and are skipped here.
var validateEnabledEndpoints = func(
	_ string,
	_ string,
	_ map[string]any,
	spec esConnection.ConnectionsSpec,
	graph *resources.Graph,
) []rules.ValidationResult {
	var results []rules.ValidationResult
	for index, c := range spec.Connections {
		// enabled defaults to true when omitted, mirroring the handler.
		if c.Enabled != nil && !*c.Enabled {
			continue
		}

		endpoints := resolveEndpoints(graph, c)
		if endpoints.source != nil && sourceDisabled(endpoints.source) {
			results = append(results, rules.ValidationResult{
				Reference: sourceRef(index),
				Message: fmt.Sprintf(
					"connection '%s' is enabled but its source '%s' is disabled; the connection will not deliver events",
					c.LocalID, endpoints.sourceID,
				),
			})
		}
		if endpoints.destination != nil && destinationDisabled(endpoints.destination) {
			results = append(results, rules.ValidationResult{
				Reference: destinationRef(index),
				Message: fmt.Sprintf(
					"connection '%s' is enabled but its destination '%s' is disabled; the connection will not deliver events",
					c.LocalID, endpoints.destinationID,
				),
			})
		}
	}
	return results
}

// connectionEndpoints is one connection entry's endpoint resolution, shared
// by every per-entry check: the parsed local ids, whether each ref parsed as
// the right kind, and the graph resources (nil when absent from the project).
type connectionEndpoints struct {
	sourceID    string
	sourceRefOK bool
	source      *resources.Resource

	destinationID    string
	destinationRefOK bool
	destination      *resources.Resource
}

// resolveEndpoints parses both endpoint refs of a connection entry and looks
// the endpoints up in the graph. Malformed or wrong-kind refs stay unresolved
// — the spec-syntax rule already reports those, so semantic checks skip them
// quietly.
func resolveEndpoints(graph *resources.Graph, c esConnection.ConnectionSpec) connectionEndpoints {
	var endpoints connectionEndpoints

	if id, ok := endpointID(c.Source, esSource.ResourceKind); ok {
		endpoints.sourceID = id
		endpoints.sourceRefOK = true
		endpoints.source, _ = graph.GetResource(resources.URN(id, esSource.ResourceType))
	}
	if id, ok := endpointID(c.Destination, destination.DestinationSpecKind); ok {
		endpoints.destinationID = id
		endpoints.destinationRefOK = true
		endpoints.destination, _ = graph.GetResource(resources.URN(id, destination.DestinationResourceType))
	}
	return endpoints
}

// validateEndpointsExist (V-C1): both endpoint refs must resolve to resources
// that exist in the project.
func validateEndpointsExist(index int, endpoints connectionEndpoints) []rules.ValidationResult {
	var results []rules.ValidationResult
	if endpoints.sourceRefOK && endpoints.source == nil {
		results = append(results, rules.ValidationResult{
			Reference: sourceRef(index),
			Message:   fmt.Sprintf("event stream source '%s' not found in the project", endpoints.sourceID),
		})
	}
	if endpoints.destinationRefOK && endpoints.destination == nil {
		results = append(results, rules.ValidationResult{
			Reference: destinationRef(index),
			Message:   fmt.Sprintf("destination '%s' not found in the project", endpoints.destinationID),
		})
	}
	return results
}

// ValidatePairUniqueness (V-C3): the same source–destination pair can only be
// connected once in the project. The count runs over every project connection
// of either family, so duplicates are flagged whether they sit in this spec or
// in another one. Shared with the rETL connection rules so both families word
// the failure identically; reference is where the caller reports it.
func ValidatePairUniqueness(edges []ConnectionEdge, pair ConnectionEdge, reference string) []rules.ValidationResult {
	count := 0
	for _, e := range edges {
		if e == pair {
			count++
		}
	}
	if count <= 1 {
		return nil
	}

	_, sourceID, _ := strings.Cut(pair.SourceURN, ":")
	_, destinationID, _ := strings.Cut(pair.DestinationURN, ":")
	return []rules.ValidationResult{{
		Reference: reference,
		Message: fmt.Sprintf(
			"source '%s' and destination '%s' are connected more than once in the project; a source-destination pair can only be connected once",
			sourceID, destinationID,
		),
	}}
}

// validateDestinationHasOnlyEventStreamSources (V-E1): an event stream source
// cannot share a destination with a rETL source — every project connection to
// this destination must come from an event stream source. The edge scan covers
// both connection families, so the clash is reported here as well as from the
// rETL side. This is enforced only in the webapp today, so the CLI is the last
// line of defense.
func validateDestinationHasOnlyEventStreamSources(edges []ConnectionEdge, index int, destinationID string) []rules.ValidationResult {
	destinationURN := resources.URN(destinationID, destination.DestinationResourceType)
	sourcePrefix := esSource.ResourceType + ":"

	var results []rules.ValidationResult
	for _, e := range edges {
		if e.DestinationURN != destinationURN || strings.HasPrefix(e.SourceURN, sourcePrefix) {
			continue
		}
		_, foreignID, _ := strings.Cut(e.SourceURN, ":")
		results = append(results, rules.ValidationResult{
			Reference: destinationRef(index),
			Message: fmt.Sprintf(
				"destination '%s' is also connected to rETL source '%s' in this project; a destination cannot receive from both event stream and rETL sources",
				destinationID, foreignID,
			),
		})
	}
	return results
}

// validateSourceTypeCompatibility checks V-C4 — the destination definition's
// supported source types must include the source's mapped type. Once the type
// is supported it also runs the two config checks that depend on it: V-C5, the
// fields the definition requires for that type to connect, and V-C8, the
// settings the destination declares for it.
func validateSourceTypeCompatibility(
	registry *definitions.Registry,
	graph *resources.Graph,
	index int,
	endpoints connectionEndpoints,
) []rules.ValidationResult {
	// A source resource without a type cannot reach a built graph — the
	// source's own spec rules require one — so there is nothing to report
	// here without it.
	sourceType, _ := endpoints.source.Data()[esSource.SourceDefinitionKey].(string)
	if sourceType == "" {
		return nil
	}

	// Destination resources always carry *destination.DestinationResource;
	// anything else is the destination provider's corruption, not this
	// rule's to report.
	destinationData, ok := endpoints.destination.RawData().(*destination.DestinationResource)
	if !ok {
		return nil
	}

	// An unregistered (type, version) pair is the destination spec-syntax
	// rule's concern; skip quietly here.
	registered, err := registry.Get(destinationData.Type, destinationData.DefinitionVersion)
	if err != nil {
		return nil
	}

	// Event stream SDK source definitions carry no source category upstream,
	// so the token resolves from the definition type alone.
	token := common.SourceTypeToken(sourceType, "")
	supported := registered.SupportedSourceTypes()
	if !slices.Contains(supported, token) {
		return []rules.ValidationResult{{
			Reference: destinationRef(index),
			Message: fmt.Sprintf(
				"destination '%s' (type '%s') does not support source '%s': source type '%s' is not among supported source types: %s",
				endpoints.destinationID, destinationData.Type, endpoints.sourceID, token, strings.Join(supported, ", "),
			),
		}}
	}

	return append(
		ValidateDestinationConfig(registered, destinationRef(index), endpoints.destinationID, token, destinationData.Config),
		ValidateLinkedAccountKeys(graph, registered, destinationRef(index), endpoints.destinationID, token, destinationData.Config)...,
	)
}

// ValidateDestinationConfig runs the two destination config checks connecting a
// source of sourceType depends on: the fields the definition requires for it in
// the mode it connects in (V-C5), and an entry for it in a settings block
// (V-C8), which a source type with an implied mode does without. Shared with
// the rETL connection rules so both families demand the same config and word
// the failures identically; reference is where the caller reports them.
func ValidateDestinationConfig(
	registered *definitions.RegisteredDefinition,
	reference string,
	destinationID string,
	sourceType string,
	config map[string]any,
) []rules.ValidationResult {
	var results []rules.ValidationResult
	if missing := missingRequiredConfigKeys(registered, sourceType, config); len(missing) > 0 {
		results = append(results, rules.ValidationResult{
			Reference: reference,
			Message: fmt.Sprintf(
				"destination '%s' config is missing fields required to connect a '%s' source: %s",
				destinationID, sourceType, strings.Join(missing, ", "),
			),
		})
	}
	// A source type with an implied mode needs no entry: today that is a
	// warehouse source on a definition whose only warehouse mode is cloud. The
	// backend runs such a destination without connectionMode.warehouse, and the
	// dashboard leaves it out on older ones, so demanding it fails specs
	// imported from them over a field that changes nothing. A written entry is
	// still checked by the destination's own config rule. A definition that
	// offers a warehouse source a second mode implies none, so this check
	// applies to it again (see RegisteredDefinition.ImpliedConnectionMode).
	if registered.ImpliedConnectionMode(sourceType) != "" {
		return results
	}
	if candidates := settingsBlocksMissingSourceType(registered, sourceType, config); len(candidates) > 0 {
		results = append(results, rules.ValidationResult{
			Reference: reference,
			Message: fmt.Sprintf(
				"destination '%s' config has no '%s' entry for source type '%s'",
				destinationID, strings.Join(candidates, "' or '"), sourceType,
			),
		})
	}
	return results
}

// ValidateLinkedAccountKeys is V-C5 for the keys a destination leaves to its
// linked account: each one the connection's mode needs must have a value in
// the account spec. An account that is not in the project, such as one named
// by its remote ID, cannot be checked locally and is skipped.
func ValidateLinkedAccountKeys(
	graph *resources.Graph,
	registered *definitions.RegisteredDefinition,
	reference string,
	destinationID string,
	sourceType string,
	config map[string]any,
) []rules.ValidationResult {
	missing, accountID, checked := destination.LinkedAccountMissingKeys(graph, registered, sourceType, config)
	if !checked || len(missing) == 0 {
		return nil
	}
	return []rules.ValidationResult{{
		Reference: reference,
		Message: fmt.Sprintf(
			"destination '%s' takes %s from account '%s', which has no value for it: a '%s' source connecting in %s mode needs it",
			destinationID, strings.Join(missing, ", "), accountID, sourceType, registered.ConnectMode(sourceType, config),
		),
	}}
}

// settingsBlocksMissingSourceType (V-C8): a destination declares its per-source
// connection settings in blocks keyed by source type — connection_mode today —
// so connecting a source needs an entry for its type in one of them. It returns
// the blocks that could hold the entry but do not, so the caller's error names
// only the ones the author can actually write to; an empty result means there
// is nothing to report.
func settingsBlocksMissingSourceType(
	registered *definitions.RegisteredDefinition,
	sourceType string,
	config map[string]any,
) []string {
	required := connectTimeRequiredKeys(registered, sourceType, config)

	var candidates []string
	for _, key := range registered.SourceTypeConfigKeys() {
		// Asking for an entry the config model would reject as an unknown
		// field leaves an error nobody can clear.
		if !registered.AcceptsSourceTypeEntry(key, sourceType) {
			continue
		}
		// V-C5 already reports this key for this source type. One mistake,
		// one error.
		if slices.Contains(required, key) {
			return nil
		}

		raw := config[key]
		block, isObject := raw.(map[string]any)

		// A non-nil value of the wrong type is the destination config rule's
		// to report, so drop the block here. A written-but-null one is not:
		// mapstructure decodes null into a nil field without complaint, so no
		// rule would flag it, and it names no source type either — deferring
		// it would hand the check off to nobody.
		if raw != nil && !isObject {
			continue
		}
		if _, found := block[sourceType]; found {
			return nil
		}
		candidates = append(candidates, key)
	}

	// An empty result also covers the case where no block can name this source
	// type, so there is nowhere for the author to write the entry an error
	// would ask for.
	return candidates
}

// missingRequiredConfigKeys (V-C5) returns the definition-required config keys
// for the given source type that the destination's config does not carry.
func missingRequiredConfigKeys(
	registered *definitions.RegisteredDefinition,
	sourceType string,
	config map[string]any,
) []string {
	var missing []string
	for _, key := range connectTimeRequiredKeys(registered, sourceType, config) {
		// flat config fields: the destination spec carries them as maps keyed
		// "present" means the map has an entry for the connecting source's
		// type, and a miss is reported as <key>.<source type>.
		if slices.Contains(registered.SourceTypeConfigKeys(), key) {
			block, _ := config[key].(map[string]any)
			if _, present := block[sourceType]; !present {
				missing = append(missing, fmt.Sprintf("%s.%s", key, sourceType))
			}
			continue
		}
		if _, present := config[key]; !present {
			missing = append(missing, key)
		}
	}
	return missing
}

// connectTimeRequiredKeys returns the keys the definition requires for a source
// of this type to connect, in the mode the destination spec declares for it.
// Only the spec can say for an event stream source: ConnectionModes lists the
// modes a destination supports, not the one a connection runs in, so inferring
// from a source type that offers exactly one would tie this check's coverage
// to definition metadata — a destination gaining a mode would switch it off
// silently. The warehouse exception fails closed the same way: it holds only
// while cloud is the single warehouse mode.
//
// An undeclared mode reads as the implied one, which only a warehouse source on
// a cloud-only definition has (see RegisteredDefinition.ConnectMode); without
// one it reads as "", which no definition can list as a mode, so the lookup
// misses and this source type requires nothing. Keys a linked account supplies
// are not required (see RegisteredDefinition.RequiredKeysToConnect).
func connectTimeRequiredKeys(
	registered *definitions.RegisteredDefinition,
	sourceType string,
	config map[string]any,
) []string {
	return registered.RequiredKeysToConnect(sourceType, config)
}

// ConnectionEdge is one project connection reduced to its endpoint URNs.
type ConnectionEdge struct {
	SourceURN      string
	DestinationURN string
}

// connectionResourceTypes are the project-managed connection kinds the
// topology scan folds together. Both publish their endpoints under the same
// graph keys — retl/connection/model.go repeats the event stream names
// deliberately for this — so one read shape covers both families.
var connectionResourceTypes = []string{
	esConnection.EventStreamConnectionResourceType,
	retlConnection.ResourceType,
}

// ProjectConnectionEdges reduces every project-managed connection in the graph,
// event stream and rETL alike, to its endpoint URN pair for the topology checks
// (V-C3, V-E1, V-R1). Folding both families into one scan is what lets a
// cross-family clash be diagnosed from whichever side declares it. Known
// limitation: only project-managed connections are visible — a connection that
// exists remotely but is not in the project is invisible at validate time.
//
// Edges stay a slice with one entry per declared connection rather than a
// count keyed by pair: V-E1 must fire once for every place the offending
// edge is written in the YAML, so the author sees an error against each
// declaration they have to fix.
func ProjectConnectionEdges(graph *resources.Graph) []ConnectionEdge {
	var edges []ConnectionEdge
	for _, resourceType := range connectionResourceTypes {
		for _, res := range graph.ResourcesByType(resourceType) {
			data := res.Data()
			src, srcOK := data[esConnection.SourceKey].(*resources.PropertyRef)
			dst, dstOK := data[esConnection.DestinationKey].(*resources.PropertyRef)
			if !srcOK || !dstOK {
				continue
			}
			edges = append(edges, ConnectionEdge{SourceURN: src.URN, DestinationURN: dst.URN})
		}
	}
	return edges
}

// sourceDisabled reports whether a source graph resource is explicitly
// disabled; the handler resolves the spec's default before the graph is
// built, so the flag is always present.
func sourceDisabled(res *resources.Resource) bool {
	enabled, ok := res.Data()[esSource.EnabledKey].(bool)
	return ok && !enabled
}

// destinationDisabled reports whether a destination graph resource is
// disabled.
func destinationDisabled(res *resources.Resource) bool {
	destinationData, ok := res.RawData().(*destination.DestinationResource)
	return ok && !destinationData.Enabled
}

// connectionRef, sourceRef, and destinationRef build the JSON-pointer
// references for the connection entry at index and its endpoint fields.
func connectionRef(index int) string {
	return fmt.Sprintf("/connections/%d", index)
}

func sourceRef(index int) string {
	return connectionRef(index) + "/source"
}

func destinationRef(index int) string {
	return connectionRef(index) + "/destination"
}

// endpointID extracts the local id from a "#<kind>:<id>" endpoint reference.
// Malformed or wrong-kind refs return ok=false — the spec-syntax rule already
// reports those, so semantic checks skip the entry quietly.
func endpointID(ref, wantKind string) (string, bool) {
	// esConnection.ScalarRefRegex is the same pattern the handler parses with,
	// so semantic checks and parsing agree on what a reference looks like.
	matches := esConnection.ScalarRefRegex.FindStringSubmatch(strings.TrimSpace(ref))
	if matches == nil || matches[1] != wantKind {
		return "", false
	}
	return matches[2], true
}
