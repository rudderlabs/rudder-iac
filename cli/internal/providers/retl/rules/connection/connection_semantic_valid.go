package connection

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	prules "github.com/rudderlabs/rudder-iac/cli/internal/provider/rules"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/common"
	esRules "github.com/rudderlabs/rudder-iac/cli/internal/providers/event-stream/rules/connection"
	esSource "github.com/rudderlabs/rudder-iac/cli/internal/providers/event-stream/source"
	retlConnection "github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/connection"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

// fileBasedSourceDefinitions sync whole files rather than table rows, so they
// carry no primary key. Mirrors the server's FILE_BASED_SOURCE_DEFINITIONS
// (src/modules/retl/constants.ts) — a source kind is not exempt just because an
// exemption exists for its warehouse.
var fileBasedSourceDefinitions = []string{"s3", "sftp"}

// lookoutAudienceSourceID is the source externalId config-backend requires
// before it accepts membership history (LOOKOUT_AUDIENCE_EXTERNAL_ID in
// src/modules/retl/membershipHistoryConfig.ts). A CLI-managed source's
// externalId is its local id.
var lookoutAudienceSourceID = regexp.MustCompile(`^lookout:audience:.+$`)

// NewConnectionSemanticValidRule validates the cross-resource concerns of a
// rETL connection: that both endpoints exist, that the topology they form is
// allowed, and that the connection agrees with the flow the destination runs.
// retl/docs/connection-semantic-valid.docs.yaml enumerates the checks.
func NewConnectionSemanticValidRule(registry *definitions.Registry) rules.Rule {
	return prules.NewTypedRule(
		"retl/connection/semantic-valid",
		rules.Error,
		"retl connection endpoints must exist in the project and form a valid, compatible topology",
		rules.Examples{},
		prules.NewSemanticPatternValidator(
			prules.V1VersionPatterns(retlConnection.ResourceKind),
			func(_ string, _ string, _ map[string]any, spec retlConnection.ConnectionsSpec, graph *resources.Graph) []rules.ValidationResult {
				return validateConnectionsSemantic(registry, spec, graph)
			},
		),
	)
}

// NewConnectionEnabledEndpointsRule warns when an enabled connection points at
// a disabled endpoint (V-C7): the API accepts it, but the connection will not
// sync until both endpoints are enabled.
func NewConnectionEnabledEndpointsRule() rules.Rule {
	return prules.NewTypedRule(
		"retl/connection/enabled-endpoints-valid",
		rules.Warning,
		"an enabled retl connection needs both its endpoints enabled to sync",
		rules.Examples{},
		prules.NewSemanticPatternValidator(
			prules.V1VersionPatterns(retlConnection.ResourceKind),
			validateEnabledEndpoints,
		),
	)
}

func validateConnectionsSemantic(
	registry *definitions.Registry,
	spec retlConnection.ConnectionsSpec,
	graph *resources.Graph,
) []rules.ValidationResult {
	edges := esRules.ProjectConnectionEdges(graph)

	var results []rules.ValidationResult
	for index, c := range spec.Connections {
		endpoints := resolveEndpoints(graph, c)

		results = append(results, validateEndpointsExist(index, endpoints)...)

		// Every check below is about the topology two existing endpoints form.
		// Run on an entry missing one of them they report on a shape the author
		// has not written yet — a pair that is only duplicated because the
		// dangling edge names the same URNs, or a destination that looks shared
		// because this connection's own source is absent — burying the one
		// error that has to be fixed first.
		if !endpoints.resolved() {
			continue
		}

		pair := esRules.ConnectionEdge{SourceURN: endpoints.sourceURN, DestinationURN: endpoints.destinationURN}
		results = append(results, esRules.ValidatePairUniqueness(edges, pair, connectionRef(index))...)
		results = append(results, validateDestinationSources(edges, index, endpoints, runsDestinationSpecificFlow(registry, endpoints))...)

		entry := connectionEntry{graph: graph, index: index, endpoints: endpoints, config: c.Config}
		results = append(results, validateDestinationCompatibility(registry, entry)...)
		results = append(results, validateSourceCapability(entry)...)
		results = append(results, validateMembershipHistory(entry)...)
	}
	return results
}

// validateMembershipHistory mirrors the backend's refusal to enable membership
// history on anything but a Lookout audience source. Turning it off, or only
// setting its retention, is accepted on any source.
func validateMembershipHistory(entry connectionEntry) []rules.ValidationResult {
	settings := entry.config.SyncSettings
	if settings == nil || settings.MembershipHistory == nil || settings.MembershipHistory.Enabled == nil || !*settings.MembershipHistory.Enabled {
		return nil
	}
	if lookoutAudienceSourceID.MatchString(entry.endpoints.sourceID) {
		return nil
	}
	return []rules.ValidationResult{result(configRef(entry.index)+"/sync_settings/membership_history/enabled", fmt.Sprintf(
		"membership history can only be enabled for a Lookout audience source; rETL source '%s' is not one", entry.endpoints.sourceID,
	))}
}

// validateEnabledEndpoints (V-C7): a connection marked enabled should have both
// its source and destination enabled — otherwise it will never sync. Endpoints
// missing from the graph are the semantic-valid rule's concern and are skipped
// here.
var validateEnabledEndpoints = func(
	_ string,
	_ string,
	_ map[string]any,
	spec retlConnection.ConnectionsSpec,
	graph *resources.Graph,
) []rules.ValidationResult {
	var results []rules.ValidationResult
	for index, c := range spec.Connections {
		// enabled defaults to true when omitted, mirroring the handler.
		if c.Enabled != nil && !*c.Enabled {
			continue
		}

		endpoints := resolveEndpoints(graph, c)

		if res := endpoints.source; res != nil {
			// Every rETL source handler resolves the spec's default before the
			// graph is built, so the flag is always present.
			if enabled, ok := res.Data()[retlConnection.SourceEnabledKey].(bool); ok && !enabled {
				results = append(results, result(sourceRef(index), fmt.Sprintf(
					"connection '%s' is enabled but its source '%s' is disabled; the connection will not sync",
					c.LocalID, endpoints.sourceID,
				)))
			}
		}

		if res := endpoints.destination; res != nil {
			if data, ok := res.RawData().(*destination.DestinationResource); ok && !data.Enabled {
				results = append(results, result(destinationRef(index), fmt.Sprintf(
					"connection '%s' is enabled but its destination '%s' is disabled; the connection will not sync",
					c.LocalID, endpoints.destinationID,
				)))
			}
		}
	}
	return results
}

// connectionEndpoints is one connection entry's endpoint resolution, shared by
// every per-entry check: the parsed local ids and URNs, whether each ref parsed
// as the right family, and the graph resources (nil when absent from the
// project).
type connectionEndpoints struct {
	sourceID    string
	sourceURN   string
	sourceKind  retlConnection.SourceKind
	sourceRefOK bool
	source      *resources.Resource

	destinationID    string
	destinationURN   string
	destinationRefOK bool
	destination      *resources.Resource
}

// sourceDefinition is the warehouse definition the source resource names. The
// source's own spec rules require one before a graph is built, so it is empty
// only on a resource no check here can say anything about.
func (e connectionEndpoints) sourceDefinition() string {
	definition, _ := e.source.Data()[retlConnection.SourceDefinitionKey].(string)
	return definition
}

// connectionEntry is what the compatibility checks read about one connection
// entry whose endpoints both resolved. registered and flow are known only once
// the destination has passed its prerequisites, so only the checks behind those
// read them.
type connectionEntry struct {
	graph      *resources.Graph
	index      int
	endpoints  connectionEndpoints
	config     retlConnection.ConfigSpec
	registered *definitions.RegisteredDefinition
	flow       retlConnection.Flow
}

// resolved reports whether both endpoints are references this rule owns and
// resources the project actually holds — the precondition of every check that
// reasons about the topology rather than about one endpoint.
func (e connectionEndpoints) resolved() bool {
	return e.sourceRefOK && e.destinationRefOK && e.source != nil && e.destination != nil
}

// resolveEndpoints parses both endpoint refs of a connection entry and looks
// the endpoints up in the graph. Malformed or wrong-family refs stay unresolved
// — the spec-syntax rule already reports those, so semantic checks skip them
// quietly.
func resolveEndpoints(graph *resources.Graph, c retlConnection.ConnectionSpec) connectionEndpoints {
	var endpoints connectionEndpoints

	if kind, id, ok := retlConnection.RefID(c.Source); ok {
		if sourceKind, known := retlConnection.SourceKindByKind(kind); known {
			endpoints.sourceID = id
			endpoints.sourceKind = sourceKind
			endpoints.sourceURN = resources.URN(id, sourceKind.ResourceType)
			endpoints.sourceRefOK = true
			endpoints.source, _ = graph.GetResource(endpoints.sourceURN)
		}
	}
	if kind, id, ok := retlConnection.RefID(c.Destination); ok && kind == destination.DestinationSpecKind {
		endpoints.destinationID = id
		endpoints.destinationURN = resources.URN(id, destination.DestinationResourceType)
		endpoints.destinationRefOK = true
		endpoints.destination, _ = graph.GetResource(endpoints.destinationURN)
	}
	return endpoints
}

// validateEndpointsExist implements V-C1.
func validateEndpointsExist(index int, endpoints connectionEndpoints) []rules.ValidationResult {
	var results []rules.ValidationResult
	if endpoints.sourceRefOK && endpoints.source == nil {
		results = append(results, result(sourceRef(index), fmt.Sprintf(
			"rETL source '%s' not found in the project", endpoints.sourceID,
		)))
	}
	if endpoints.destinationRefOK && endpoints.destination == nil {
		results = append(results, result(destinationRef(index), fmt.Sprintf(
			"destination '%s' not found in the project", endpoints.destinationID,
		)))
	}
	return results
}

// runsDestinationSpecificFlow reports whether the connection's destination
// drives rETL through its own flow. A destination this rule cannot read or
// whose definition is unregistered counts as not, as validateDestinationCompatibility
// skips those too.
func runsDestinationSpecificFlow(registry *definitions.Registry, endpoints connectionEndpoints) bool {
	destinationData, ok := endpoints.destination.RawData().(*destination.DestinationResource)
	if !ok {
		return false
	}
	registered, err := registry.Get(destinationData.Type, destinationData.DefinitionVersion)
	if err != nil {
		return false
	}
	return retlConnection.UsesDestinationSpecificFlow(registered.APIType)
}

// validateDestinationSources enforces the two rules about who else may feed a
// destination: an event stream source may not share it (V-E1), and neither may
// a second rETL source (V-R1). Both are enforced in the webapp only, so the CLI
// is the last line of defense. A destination-specific destination is exempt
// from V-R1, as the backend allows it several rETL connections
// (connection-constraints.ts); a source-destination pair still connects once,
// because the import matcher pairs remote and local connections by endpoints.
func validateDestinationSources(edges []esRules.ConnectionEdge, index int, endpoints connectionEndpoints, multipleRETLSources bool) []rules.ValidationResult {
	esSourcePrefix := esSource.ResourceType + ":"

	var results []rules.ValidationResult
	for _, e := range edges {
		if e.DestinationURN != endpoints.destinationURN {
			continue
		}
		_, foreignID, _ := strings.Cut(e.SourceURN, ":")

		switch {
		case strings.HasPrefix(e.SourceURN, esSourcePrefix):
			results = append(results, result(destinationRef(index), fmt.Sprintf(
				"destination '%s' is also connected to event stream source '%s' in this project; a destination cannot receive from both event stream and rETL sources",
				endpoints.destinationID, foreignID,
			)))
		case e.SourceURN != endpoints.sourceURN && !multipleRETLSources:
			results = append(results, result(destinationRef(index), fmt.Sprintf(
				"destination '%s' is also connected to rETL source '%s' in this project; a destination can only receive from one rETL source",
				endpoints.destinationID, foreignID,
			)))
		}
	}
	return results
}

// validateDestinationCompatibility runs the checks that need the destination
// definition and, through it, the flow the connection runs — V-R2 among them,
// since the sync behaviour has to suit both endpoints. A prerequisite failure
// stops the rest: a check written in terms of a flow that could not be
// derived, or of a destination that takes no warehouse source at all, would
// only bury the error the author has to fix first. Independent prerequisites
// are still all reported before stopping.
func validateDestinationCompatibility(registry *definitions.Registry, entry connectionEntry) []rules.ValidationResult {
	// Destination resources always carry *destination.DestinationResource;
	// anything else is the destination provider's corruption, not this rule's
	// to report.
	destinationData, ok := entry.endpoints.destination.RawData().(*destination.DestinationResource)
	if !ok {
		return nil
	}

	// An unregistered (type, version) pair is the destination spec-syntax
	// rule's concern; skip quietly here.
	registered, err := registry.Get(destinationData.Type, destinationData.DefinitionVersion)
	if err != nil {
		return nil
	}

	// ClassifyFlow is the same derivation the backend runs. On Customer.io a
	// spec without destination_config or object is a legacy JSON mapper
	// connection: it validates as one so an imported connection stays
	// manageable, and the handler refuses to create a new one. An object aimed at
	// a destination without the visual mapper (V-R5) is independent of whether
	// that destination takes rETL sources at all (V-C4), so it waits until V-C4
	// has had its say rather than hiding it.
	var (
		supported        = registered.SupportedSourceTypes()
		flow, flowErr    = retlConnection.ClassifyFlow(registered.APIType, registered.SupportsVisualMapper(), registered.SupportsVisualMapperV2(), entry.config.Object, entry.config.DestinationConfig != nil)
		acceptsWarehouse = slices.Contains(supported, common.SourceTypeWarehouse)
	)

	// V-C4: rETL sources reach a destination as warehouse sources, so the
	// definition has to declare that source type.
	var blocking []rules.ValidationResult
	if !acceptsWarehouse {
		blocking = append(blocking, result(destinationRef(entry.index), fmt.Sprintf(
			"destination '%s' (type '%s') does not accept rETL sources: source type '%s' is not among supported source types: %s",
			entry.endpoints.destinationID, destinationData.Type, common.SourceTypeWarehouse, strings.Join(supported, ", "),
		)))
	}
	if flowErr != nil {
		blocking = append(blocking, result(configRef(entry.index)+"/object", flowErr.Error()))
	}
	// Everything below is written in terms of a flow and a warehouse-capable
	// destination, so neither can be checked past these.
	if len(blocking) > 0 {
		return blocking
	}

	entry.registered, entry.flow = registered, flow

	results := validateDestinationConfig(entry, destinationData.Config)
	// The non-JSON flows declare the destination's field set up front, so
	// constants and an event belong to the JSON mapper alone whichever of them
	// a connection runs. What they do with identifiers differs, so the rest is
	// per flow rather than shared. The destination-specific flow names its
	// target in destination_config, which no other flow carries.
	switch flow {
	case retlConnection.FlowDestinationSpecific:
		results = append(results, validateDestinationSpecific(entry.index, registered.APIType, entry.config)...)
	case retlConnection.FlowJSONMapper:
		results = append(results, legacyJSONMapperHint(entry.index, registered.APIType, validateJSONMappings(entry.index, entry.config))...)
		results = append(results, destinationConfigNotAllowed(entry.index, registered.APIType, entry.config)...)
	default:
		results = append(results, validateMappedMappings(entry.index, entry.config, flow)...)
		results = append(results, destinationConfigNotAllowed(entry.index, registered.APIType, entry.config)...)
	}
	return append(results, validateSyncBehaviour(entry)...)
}

// legacyJSONMapperHint adds the likelier fix to the JSON mapper diagnostics of
// a Customer.io connection without destination_config. Such a spec is read as
// a legacy JSON mapper connection, but a new Customer.io connection written
// without destination_config fails the JSON mapper checks too, and those alone
// would point the author at user_id and anonymous_id rather than at the
// missing block.
func legacyJSONMapperHint(index int, apiType string, results []rules.ValidationResult) []rules.ValidationResult {
	if len(results) == 0 || !retlConnection.UsesDestinationSpecificFlow(apiType) {
		return results
	}
	return append(results, result(configRef(index)+"/destination_config", fmt.Sprintf(
		"'destination_config' is missing: a new connection to destination api type %q needs 'object' under 'destination_config'; without it the connection is validated as a legacy JSON mapper connection, which can be imported and updated but not created",
		apiType,
	)))
}

// destinationConfigNotAllowed rejects destination_config on every flow but the
// destination-specific one, the only flow with a config of its own to carry.
func destinationConfigNotAllowed(index int, apiType string, config retlConnection.ConfigSpec) []rules.ValidationResult {
	if config.DestinationConfig == nil {
		return nil
	}
	return []rules.ValidationResult{result(configRef(index)+"/destination_config", fmt.Sprintf(
		"'destination_config' is not allowed: destination api type %q does not run a destination-specific rETL flow", apiType,
	))}
}

// validateDestinationSpecific covers the destination-specific flow. The API
// refuses a top-level object, an event and constants on it, the flow does not
// support a cursor column yet, and destination_config is where the connection
// names its target: the audience for Customer.io Audience, the object for
// Customer.io. Customer.io Audience stores exactly one identifier. Identifier
// targets are the destination's own fields, so neither they nor the mappings
// have reserved targets here.
func validateDestinationSpecific(index int, apiType string, config retlConnection.ConfigSpec) []rules.ValidationResult {
	var results []rules.ValidationResult

	if config.Object != nil {
		results = append(results, result(configRef(index)+"/object",
			"'object' is not allowed with a destination-specific flow; set the target under 'destination_config'"))
	}
	if len(config.Constants) > 0 {
		results = append(results, result(configRef(index)+"/constants", "'constants' is not allowed with a destination-specific flow"))
	}
	if config.Event != nil {
		results = append(results, result(configRef(index)+"/event", "'event' is not allowed with a destination-specific flow"))
	}
	if config.CursorColumn != "" {
		results = append(results, result(configRef(index)+"/cursor_column", "'cursor_column' is not allowed with a destination-specific flow"))
	}

	var required, excluded string
	switch apiType {
	case retlConnection.CustomerIOAudienceAPIType:
		required, excluded = "audience_id", "object"
		if len(config.Identifiers) != 1 {
			results = append(results, result(configRef(index)+"/identifiers", fmt.Sprintf(
				"destination api type %q supports a single identifier, found %d", apiType, len(config.Identifiers),
			)))
		}
	case retlConnection.CustomerIOAPIType:
		required, excluded = "object", "audience_id"
	}

	destinationConfig := config.DestinationConfig
	if destinationConfig == nil {
		return append(results, result(configRef(index)+"/destination_config", fmt.Sprintf(
			"'destination_config' is required for destination api type %q: set '%s'", apiType, required,
		)))
	}

	fields := map[string]bool{
		"audience_id": destinationConfig.AudienceID != nil,
		"object":      destinationConfig.Object != nil,
	}
	if !fields[required] {
		results = append(results, result(configRef(index)+"/destination_config/"+required, fmt.Sprintf(
			"'%s' is required for destination api type %q", required, apiType,
		)))
	}
	if fields[excluded] {
		results = append(results, result(configRef(index)+"/destination_config/"+excluded, fmt.Sprintf(
			"'%s' is not allowed for destination api type %q, which takes '%s'", excluded, apiType, required,
		)))
	}
	// The destination config lists mirror as a Customer.io behaviour, but the backend accepts only
	// upsert for events, and a replacement deletes the old connection before the create is refused.
	if apiType == retlConnection.CustomerIOAPIType && destinationConfig.Object != nil && *destinationConfig.Object == "event" && config.SyncBehaviour == string(retlClient.SyncBehaviourMirror) {
		results = append(results, result(configRef(index)+"/sync_behaviour",
			"'sync_behaviour' must be upsert when destination_config 'object' is event: Customer.io events cannot be mirrored"))
	}
	return results
}

// validateDestinationConfig runs the destination-side config checks for a
// warehouse source that the event stream rules share (V-C5, and V-C8 unless
// cloud is the destination's only warehouse mode, when it implies the entry),
// plus the object-mapping restriction on hyphenated destination names (V-R10).
func validateDestinationConfig(entry connectionEntry, config map[string]any) []rules.ValidationResult {
	results := esRules.ValidateDestinationConfig(
		entry.registered, destinationRef(entry.index), entry.endpoints.destinationID, common.SourceTypeWarehouse, config,
	)
	results = append(results, esRules.ValidateLinkedAccountKeys(
		entry.graph, entry.registered, destinationRef(entry.index), entry.endpoints.destinationID, common.SourceTypeWarehouse, config,
	)...)

	// The object mapping response mapper splits the destination name on "-", so
	// a hyphenated name cannot be put back together; the backend refuses the
	// combination rather than delivering to the wrong object.
	registered := entry.registered
	if entry.flow == retlConnection.FlowObjectMapping && (strings.Contains(registered.APIType, "-") || strings.Contains(registered.Type, "-")) {
		results = append(results, result(destinationRef(entry.index), fmt.Sprintf(
			"destination '%s' (type '%s', api type '%s') cannot be used with object mapping: its name contains a hyphen, which the backend cannot reconstruct",
			entry.endpoints.destinationID, registered.Type, registered.APIType,
		)))
	}

	return results
}

// validateMappedMappings covers the two flows whose destination declares its
// field set up front. Constants and events belong to the JSON mapper alone
// (V-R5) on both, and mappings may be absent on both (V-R9b). Each message
// names the flow the connection was classified as, because the spec never
// names one and the reader has no other way to tell which rules they are
// being held to.
//
// Everything after that is object mapping's alone. It stores exactly one
// identifier (V-R4) and synthesises `user_id` and `context.externalId[0].id`
// from it, so a user mapping aimed at either would be folded into the
// identifiers and never come back where it was written. The visual mapper v2
// flow does neither: every identifier is carried through to
// `identifierMappings` and mappings stay separate as `fieldMappings`, so it
// takes as many identifiers as the destination has fields to match on and
// reserves no mapping target. Capping it at one would refuse the shape these
// destinations are actually used in: the Google Ads payload behind DEX-1108
// matches on six.
func validateMappedMappings(index int, config retlConnection.ConfigSpec, flow retlConnection.Flow) []rules.ValidationResult {
	var results []rules.ValidationResult

	if len(config.Constants) > 0 {
		results = append(results, result(configRef(index)+"/constants", fmt.Sprintf(
			"'constants' is not allowed with %s", flow.Label(),
		)))
	}
	if config.Event != nil {
		results = append(results, result(configRef(index)+"/event", fmt.Sprintf(
			"'event' is not allowed with %s", flow.Label(),
		)))
	}
	if flow != retlConnection.FlowObjectMapping {
		return results
	}

	if len(config.Identifiers) != 1 {
		results = append(results, result(configRef(index)+"/identifiers", fmt.Sprintf(
			"object mapping supports a single identifier, found %d", len(config.Identifiers),
		)))
	}

	return append(results, reservedMappingTargets(index, config.Mappings, retlConnection.UserIDTarget, retlConnection.ExternalIDTarget)...)
}

// validateJSONMappings covers the JSON mapper flow: identifiers target the two
// reserved user identities (V-R4), mappings are what the connection delivers so
// they cannot be empty (V-R9b), and a mapping aimed at an identifier target
// would not survive a round trip.
func validateJSONMappings(index int, config retlConnection.ConfigSpec) []rules.ValidationResult {
	var results []rules.ValidationResult

	for i, identifier := range config.Identifiers {
		if identifier.To == retlConnection.UserIDTarget || identifier.To == retlConnection.AnonymousIDTarget {
			continue
		}
		results = append(results, result(fmt.Sprintf("%s/identifiers/%d/to", configRef(index), i), fmt.Sprintf(
			"'to' is not valid: a JSON mapping identifier must target '%s' or '%s'",
			retlConnection.UserIDTarget, retlConnection.AnonymousIDTarget,
		)))
	}

	if len(config.Mappings) == 0 {
		results = append(results, result(configRef(index)+"/mappings", "'mappings' is required with JSON mapping"))
	}

	return append(results, reservedMappingTargets(index, config.Mappings, retlConnection.UserIDTarget, retlConnection.AnonymousIDTarget)...)
}

// reservedMappingTargets is the round-trip guard: the backend folds a user
// mapping aimed at one of the flow's identifier targets into the identifiers,
// or consumes it outright, so it never comes back where it was written and the
// connection would diff on every apply.
func reservedMappingTargets(index int, mappings []retlConnection.MappingSpec, reserved ...string) []rules.ValidationResult {
	var results []rules.ValidationResult
	for i, mapping := range mappings {
		if !slices.Contains(reserved, mapping.To) {
			continue
		}
		results = append(results, result(fmt.Sprintf("%s/mappings/%d/to", configRef(index), i), fmt.Sprintf(
			"'to' is not valid: mapping to '%s' is reserved for identifiers", mapping.To,
		)))
	}
	return results
}

// validateSourceCapability runs the checks that depend only on what the
// source's warehouse can do: a primary key unless its definition is exempt
// (V-R11), SQL model support for a model source (V-R13) and sync settings
// support (V-R14). None of them reads the destination, so they run whatever
// state it is in rather than surfacing one fix at a time.
func validateSourceCapability(entry connectionEntry) []rules.ValidationResult {
	var (
		index            = entry.index
		endpoints        = entry.endpoints
		sourceDefinition = endpoints.sourceDefinition()
	)
	if sourceDefinition == "" {
		return nil
	}

	var results []rules.ValidationResult

	// V-R11: a sync needs a key to identify rows by, except for the source
	// definitions that let the backend derive one.
	primaryKey, _ := endpoints.source.Data()[retlConnection.SourcePrimaryKeyKey].(string)
	if primaryKey == "" && !slices.Contains(fileBasedSourceDefinitions, sourceDefinition) {
		results = append(results, result(sourceRef(index), fmt.Sprintf(
			"rETL source '%s' declares no primary_key, which source definition '%s' requires to sync",
			endpoints.sourceID, sourceDefinition,
		)))
	}

	// Unknown metadata is reported rather than guessed around: guessing turns a
	// backend rejection into a locally passing validation.
	warehouse, known := retlConnection.SourceWarehouseMetadata(sourceDefinition)
	if !known {
		return append(results, result(sourceRef(index), fmt.Sprintf(
			"rETL source '%s' uses source definition '%s', whose rETL capabilities this CLI version does not know; upgrade the CLI to validate this connection",
			endpoints.sourceID, sourceDefinition,
		)))
	}

	if endpoints.sourceKind.SourceType == retlClient.ModelSourceType && !warehouse.SupportsSQLModel {
		results = append(results, result(sourceRef(index), fmt.Sprintf(
			"rETL source '%s' is a SQL model, which source definition '%s' does not support",
			endpoints.sourceID, sourceDefinition,
		)))
	}

	if entry.config.SyncSettings != nil && !warehouse.SupportsSyncSettings {
		results = append(results, result(configRef(index)+"/sync_settings", fmt.Sprintf(
			"'sync_settings' is not allowed: source definition '%s' does not support sync settings", sourceDefinition,
		)))
	}

	return results
}

// validateSyncBehaviour (V-R2): the behaviour has to be one both endpoints
// accept and the spec can express on this flow, which for mirror means the
// visual-mapper-v2 and destination-specific flows alone. AcceptedSyncBehaviours
// derives that set, and the import eligibility check reads the same function
// so the two cannot disagree about which remote rows are representable;
// specSupportsSyncBehaviour carries the per-flow part, including why object
// mapping is stricter here than the backend. An empty intersection is reported
// as such rather than falling back to a permissive set, which would let a
// connection the backend refuses pass. A source whose capabilities are unknown
// is validateSourceCapability's to
// report, so there is nothing to intersect.
func validateSyncBehaviour(entry connectionEntry) []rules.ValidationResult {
	sourceDefinition := entry.endpoints.sourceDefinition()
	accepted, known := retlConnection.AcceptedSyncBehaviours(
		sourceDefinition, entry.registered.SyncBehaviours(), entry.flow,
	)
	if !known {
		return nil
	}

	reference := configRef(entry.index) + "/sync_behaviour"

	if len(accepted) == 0 {
		return []rules.ValidationResult{result(reference, fmt.Sprintf(
			"source definition '%s' and destination '%s' share no sync behaviour on %s; the connection cannot sync",
			sourceDefinition, entry.endpoints.destinationID, entry.flow.Label(),
		))}
	}
	if slices.Contains(accepted, entry.config.SyncBehaviour) {
		return nil
	}

	return []rules.ValidationResult{result(reference, fmt.Sprintf(
		"'sync_behaviour' must be one of [%s] for source definition '%s' and destination '%s' on %s",
		strings.Join(accepted, " "), sourceDefinition, entry.endpoints.destinationID, entry.flow.Label(),
	))}
}
