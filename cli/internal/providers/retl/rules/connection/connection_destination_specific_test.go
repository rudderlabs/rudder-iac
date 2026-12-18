package connection

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/customerio"
	customerioaudience "github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/customerio_audience"
	httpdest "github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/http"
	retlConnection "github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/connection"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

func destinationSpecificRegistry(t *testing.T) *definitions.Registry {
	t.Helper()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(httpdest.NewDefinition()))
	require.NoError(t, registry.Register(customerio.NewDefinition()))
	require.NoError(t, registry.Register(customerioaudience.NewDefinition()))
	return registry
}

func customerIOAudienceDestination() destinationFixture {
	return destinationFixture{
		id: "my-audience", typ: "customerio_audience", enabled: true,
		config: map[string]any{"site_id": "s", "api_key": "k", "app_api_key": "a", "region": "US", "connection_mode": map[string]any{"warehouse": "cloud"}},
	}
}

func customerIODestination() destinationFixture {
	return destinationFixture{
		id: "my-customerio", typ: "customerio", enabled: true,
		config: map[string]any{
			"site_id":         "site",
			"api_key":         "key",
			"connection_mode": map[string]any{"warehouse": "cloud"},
		},
	}
}

func audienceEntry(c *retlConnection.ConnectionSpec) {
	c.Config.SyncBehaviour = "mirror"
	c.Config.Identifiers = []retlConnection.MappingSpec{{From: "email", To: "email"}}
	c.Config.Mappings = []retlConnection.MappingSpec{{From: "plan", To: "plan"}}
	c.Config.DestinationConfig = &retlConnection.DestinationConfigSpec{AudienceID: lo.ToPtr(12345)}
}

// customerIOEntry targets no reserved identity: identifier targets are
// Customer.io's own fields on this flow.
func customerIOEntry(c *retlConnection.ConnectionSpec) {
	c.Config.Identifiers = []retlConnection.MappingSpec{{From: "user_id", To: "id"}, {From: "email", To: "email"}}
	c.Config.Mappings = []retlConnection.MappingSpec{{From: "first_name", To: "first_name"}}
	c.Config.DestinationConfig = &retlConnection.DestinationConfigSpec{Object: lo.ToPtr("person")}
}

func TestConnectionSemanticValid_DestinationSpecific(t *testing.T) {
	t.Parallel()

	registry := destinationSpecificRegistry(t)

	then := func(base func(*retlConnection.ConnectionSpec), change func(*retlConnection.ConnectionSpec)) func(*retlConnection.ConnectionSpec) {
		return func(c *retlConnection.ConnectionSpec) {
			base(c)
			change(c)
		}
	}

	tests := []struct {
		name        string
		destination destinationFixture
		mutate      func(*retlConnection.ConnectionSpec)
		expected    []rules.ValidationResult
	}{
		{
			name:        "an audience connection",
			destination: customerIOAudienceDestination(),
			mutate:      audienceEntry,
		},
		{
			name:        "an audience connection without mappings",
			destination: customerIOAudienceDestination(),
			mutate:      then(audienceEntry, func(c *retlConnection.ConnectionSpec) { c.Config.Mappings = nil }),
		},
		{
			name:        "a customer.io upsert connection",
			destination: customerIODestination(),
			mutate:      customerIOEntry,
		},
		{
			name:        "a customer.io mirror connection",
			destination: customerIODestination(),
			mutate:      then(customerIOEntry, func(c *retlConnection.ConnectionSpec) { c.Config.SyncBehaviour = "mirror" }),
		},
		{
			name:        "a customer.io event on mirror",
			destination: customerIODestination(),
			mutate: then(customerIOEntry, func(c *retlConnection.ConnectionSpec) {
				c.Config.DestinationConfig = &retlConnection.DestinationConfigSpec{Object: lo.ToPtr("event")}
				c.Config.SyncBehaviour = "mirror"
			}),
			expected: []rules.ValidationResult{{
				Reference: "/connections/0/config/sync_behaviour",
				Message:   "'sync_behaviour' must be upsert when destination_config 'object' is event: Customer.io events cannot be mirrored",
			}},
		},
		{
			// The backend loads the objects from Customer.io, so no list is kept here.
			name:        "a customer.io object this CLI has no list for",
			destination: customerIODestination(),
			mutate: then(customerIOEntry, func(c *retlConnection.ConnectionSpec) {
				c.Config.DestinationConfig = &retlConnection.DestinationConfigSpec{Object: lo.ToPtr("company")}
			}),
		},
		{
			name:        "an audience on upsert",
			destination: customerIOAudienceDestination(),
			mutate:      then(audienceEntry, func(c *retlConnection.ConnectionSpec) { c.Config.SyncBehaviour = "upsert" }),
			expected: []rules.ValidationResult{{
				Reference: "/connections/0/config/sync_behaviour",
				Message:   "'sync_behaviour' must be one of [mirror] for source definition 'postgres' and destination 'my-audience' on the destination-specific flow",
			}},
		},
		{
			name:        "customer.io on full",
			destination: customerIODestination(),
			mutate:      then(customerIOEntry, func(c *retlConnection.ConnectionSpec) { c.Config.SyncBehaviour = "full" }),
			expected: []rules.ValidationResult{{
				Reference: "/connections/0/config/sync_behaviour",
				Message:   "'sync_behaviour' must be one of [upsert mirror] for source definition 'postgres' and destination 'my-customerio' on the destination-specific flow",
			}},
		},
		{
			name:        "an audience with two identifiers",
			destination: customerIOAudienceDestination(),
			mutate: then(audienceEntry, func(c *retlConnection.ConnectionSpec) {
				c.Config.Identifiers = append(c.Config.Identifiers, retlConnection.MappingSpec{From: "user_id", To: "id"})
			}),
			expected: []rules.ValidationResult{{
				Reference: "/connections/0/config/identifiers",
				Message:   `destination api type "CUSTOMERIO_AUDIENCE" supports a single identifier, found 2`,
			}},
		},
		{
			name:        "an audience without destination_config",
			destination: customerIOAudienceDestination(),
			mutate:      then(audienceEntry, func(c *retlConnection.ConnectionSpec) { c.Config.DestinationConfig = nil }),
			expected: []rules.ValidationResult{{
				Reference: "/connections/0/config/destination_config",
				Message:   `'destination_config' is required for destination api type "CUSTOMERIO_AUDIENCE": set 'audience_id'`,
			}},
		},
		{
			// Without destination_config the spec reads as a legacy JSON mapper
			// connection. A destination-specific spec that lost the block fails
			// the JSON mapper checks, so the rule names the missing block too.
			name:        "customer.io without destination_config",
			destination: customerIODestination(),
			mutate:      then(customerIOEntry, func(c *retlConnection.ConnectionSpec) { c.Config.DestinationConfig = nil }),
			expected: []rules.ValidationResult{
				{
					Reference: "/connections/0/config/identifiers/0/to",
					Message:   `'to' is not valid: a JSON mapping identifier must target 'user_id' or 'anonymous_id'`,
				},
				{
					Reference: "/connections/0/config/identifiers/1/to",
					Message:   `'to' is not valid: a JSON mapping identifier must target 'user_id' or 'anonymous_id'`,
				},
				{
					Reference: "/connections/0/config/destination_config",
					Message:   `'destination_config' is missing: a new connection to destination api type "CUSTOMERIO" needs 'object' under 'destination_config'; without it the connection is validated as a legacy JSON mapper connection, which can be imported and updated but not created`,
				},
			},
		},
		{
			// The shape config-backend still stores for Customer.io connections
			// made before the destination-specific flow. It validates so an
			// imported connection can be updated; the handler refuses to create one.
			name:        "a legacy customer.io json mapper connection",
			destination: customerIODestination(),
			mutate: func(c *retlConnection.ConnectionSpec) {
				c.Config.Event = &retlConnection.EventSpec{Type: "identify"}
				c.Config.Constants = []retlConnection.ConstantSpec{{Key: "traits.source", Value: "warehouse"}}
			},
		},
		{
			// The JSON mapper refuses mirror, on Customer.io as anywhere else.
			name:        "a legacy customer.io json mapper connection that mirrors",
			destination: customerIODestination(),
			mutate:      func(c *retlConnection.ConnectionSpec) { c.Config.SyncBehaviour = "mirror" },
			expected: []rules.ValidationResult{{
				Reference: "/connections/0/config/sync_behaviour",
				Message:   "'sync_behaviour' must be one of [upsert] for source definition 'postgres' and destination 'my-customerio' on JSON mapping",
			}},
		},
		{
			name:        "an audience naming an object",
			destination: customerIOAudienceDestination(),
			mutate: then(audienceEntry, func(c *retlConnection.ConnectionSpec) {
				c.Config.DestinationConfig = &retlConnection.DestinationConfigSpec{Object: lo.ToPtr("person")}
			}),
			expected: []rules.ValidationResult{
				{
					Reference: "/connections/0/config/destination_config/audience_id",
					Message:   `'audience_id' is required for destination api type "CUSTOMERIO_AUDIENCE"`,
				},
				{
					Reference: "/connections/0/config/destination_config/object",
					Message:   `'object' is not allowed for destination api type "CUSTOMERIO_AUDIENCE", which takes 'audience_id'`,
				},
			},
		},
		{
			name:        "customer.io naming both",
			destination: customerIODestination(),
			mutate: then(customerIOEntry, func(c *retlConnection.ConnectionSpec) {
				c.Config.DestinationConfig.AudienceID = lo.ToPtr(1)
			}),
			expected: []rules.ValidationResult{{
				Reference: "/connections/0/config/destination_config/audience_id",
				Message:   `'audience_id' is not allowed for destination api type "CUSTOMERIO", which takes 'object'`,
			}},
		},
		{
			name:        "the fields the flow refuses",
			destination: customerIODestination(),
			mutate: then(customerIOEntry, func(c *retlConnection.ConnectionSpec) {
				c.Config.Object = lo.ToPtr("person")
				c.Config.Constants = []retlConnection.ConstantSpec{{Key: "k", Value: "v"}}
				c.Config.Event = &retlConnection.EventSpec{Type: "identify"}
				c.Config.CursorColumn = "updated_at"
			}),
			expected: []rules.ValidationResult{
				{
					Reference: "/connections/0/config/object",
					Message:   "'object' is not allowed with a destination-specific flow; set the target under 'destination_config'",
				},
				{Reference: "/connections/0/config/constants", Message: "'constants' is not allowed with a destination-specific flow"},
				{Reference: "/connections/0/config/event", Message: "'event' is not allowed with a destination-specific flow"},
				{Reference: "/connections/0/config/cursor_column", Message: "'cursor_column' is not allowed with a destination-specific flow"},
			},
		},
		{
			name:        "destination_config on the JSON mapper flow",
			destination: httpDestination(),
			mutate: func(c *retlConnection.ConnectionSpec) {
				c.Config.DestinationConfig = &retlConnection.DestinationConfigSpec{AudienceID: lo.ToPtr(1)}
			},
			expected: []rules.ValidationResult{{
				Reference: "/connections/0/config/destination_config",
				Message:   `'destination_config' is not allowed: destination api type "HTTP" does not run a destination-specific rETL flow`,
			}},
		},
		{
			name:        "mirror on the JSON mapper flow",
			destination: httpDestination(),
			mutate:      func(c *retlConnection.ConnectionSpec) { c.Config.SyncBehaviour = "mirror" },
			expected: []rules.ValidationResult{{
				Reference: "/connections/0/config/sync_behaviour",
				Message:   "'sync_behaviour' must be one of [upsert full] for source definition 'postgres' and destination 'my-http-destination' on JSON mapping",
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := connectionTo(tt.destination.id)
			tt.mutate(&c)

			graph := connectedGraph(postgresModel(), tt.destination)
			assert.Equal(t, tt.expected, validateConnectionsSemantic(registry, specOf(c), graph))
		})
	}
}

// The backend lets a destination-specific destination take several rETL
// connections, from different sources too; a pair still connects once.
func TestConnectionSemanticValid_DestinationSpecificTopology(t *testing.T) {
	t.Parallel()

	registry := destinationSpecificRegistry(t)

	graph := connectedGraph(postgresModel(), customerIOAudienceDestination())
	orders := postgresModel()
	orders.id = "orders-model"
	addSQLModelResource(graph, orders)
	addRETLConnectionResource(graph, "orders-to-audience", sqlModelURN("orders-model"), destinationResourceURN("my-audience"))

	c := connectionTo("my-audience")
	audienceEntry(&c)
	assert.Empty(t, validateConnectionsSemantic(registry, specOf(c), graph))

	addRETLConnectionResource(graph, "users-to-audience-again", sqlModelURN("users-model"), destinationResourceURN("my-audience"))
	assert.Equal(t, []rules.ValidationResult{{
		Reference: "/connections/0",
		Message:   "source 'users-model' and destination 'my-audience' are connected more than once in the project; a source-destination pair can only be connected once",
	}}, validateConnectionsSemantic(registry, specOf(c), graph))
}
