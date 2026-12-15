package connection

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUsesDestinationSpecificFlow(t *testing.T) {
	t.Parallel()

	assert.True(t, UsesDestinationSpecificFlow("CUSTOMERIO"))
	assert.True(t, UsesDestinationSpecificFlow("CUSTOMERIO_AUDIENCE"))
	assert.False(t, UsesDestinationSpecificFlow("WEBHOOK"))
	// API types are upper case everywhere in the registry, so the match is
	// exact rather than case-insensitive.
	assert.False(t, UsesDestinationSpecificFlow("customerio"))
}

func TestClassifyFlow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                   string
		apiType                string
		supportsVisualMapper   bool
		supportsVisualMapperV2 bool
		object                 *string
		destinationConfig      bool
		want                   Flow
		wantErr                string
	}{
		{
			name:    "no object is a json mapper connection",
			apiType: "WEBHOOK",
			want:    FlowJSONMapper,
		},
		{
			name:                 "a mapper destination without an object stays a json mapper connection",
			apiType:              "AM",
			supportsVisualMapper: true,
			want:                 FlowJSONMapper,
		},
		{
			name:                 "a mapper destination with an object maps objects",
			apiType:              "AM",
			supportsVisualMapper: true,
			object:               ptr("users"),
			want:                 FlowObjectMapping,
		},
		{
			name:    "an object on a non-mapper destination",
			apiType: "WEBHOOK",
			object:  ptr("users"),
			wantErr: `'object' is not allowed: destination api type "WEBHOOK" does not support object mapping`,
		},
		{
			name:                 "an explicitly empty object",
			apiType:              "AM",
			supportsVisualMapper: true,
			object:               ptr(""),
			wantErr:              "'object' must not be empty",
		},
		{
			// The vdm-next audience destinations declare supportsVisualMapperV2
			// and nothing else, so the flow follows from the metadata alone.
			name:                   "a visual mapper v2 destination",
			apiType:                "FB_CUSTOM_AUDIENCE",
			supportsVisualMapperV2: true,
			want:                   FlowVisualMapperV2,
		},
		{
			name:                   "an object on a visual mapper v2 destination",
			apiType:                "FB_CUSTOM_AUDIENCE",
			supportsVisualMapperV2: true,
			object:                 ptr("audience"),
			wantErr:                `'object' is not allowed: destination api type "FB_CUSTOM_AUDIENCE" maps fields through its own destination config, not an object`,
		},
		{
			// No shipped destination declares both flags; if one ever does, v2
			// wins rather than the object deciding.
			name:                   "both mapper flags with an object",
			apiType:                "SOMETHING_NEW",
			supportsVisualMapper:   true,
			supportsVisualMapperV2: true,
			object:                 ptr("users"),
			wantErr:                `'object' is not allowed: destination api type "SOMETHING_NEW" maps fields through its own destination config, not an object`,
		},
		{
			name:              "customer.io with destination_config runs its own flow",
			apiType:           "CUSTOMERIO",
			destinationConfig: true,
			want:              FlowDestinationSpecific,
		},
		{
			// The shape the backend still stores for connections made before
			// the destination-specific flow, and reads back as the JSON mapper.
			name:    "customer.io without destination_config or object is a legacy json mapper connection",
			apiType: "CUSTOMERIO",
			want:    FlowJSONMapper,
		},
		{
			name:              "customer.io audience runs its own flow",
			apiType:           "CUSTOMERIO_AUDIENCE",
			destinationConfig: true,
			want:              FlowDestinationSpecific,
		},
		{
			// Customer.io Audience has no legacy shape, so the missing
			// destination_config is the rules' to report on its own flow.
			name:    "customer.io audience without destination_config still runs its own flow",
			apiType: "CUSTOMERIO_AUDIENCE",
			want:    FlowDestinationSpecific,
		},
		{
			// A top-level object without destination_config stays on the
			// destination-specific flow, whose rules point at destination_config.
			name:    "customer.io with an object and no destination_config",
			apiType: "CUSTOMERIO",
			object:  ptr("person"),
			want:    FlowDestinationSpecific,
		},
		{
			// Every other input here says object mapping, so this pins that the
			// destination decides the flow; the object is the callers' to refuse.
			name:                   "a destination-specific flow that otherwise maps objects",
			apiType:                "CUSTOMERIO_AUDIENCE",
			supportsVisualMapper:   true,
			supportsVisualMapperV2: true,
			object:                 ptr("users"),
			want:                   FlowDestinationSpecific,
		},
		{
			name:    "a destination-specific flow with an empty object",
			apiType: "CUSTOMERIO",
			object:  ptr(""),
			want:    FlowDestinationSpecific,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			flow, err := ClassifyFlow(test.apiType, test.supportsVisualMapper, test.supportsVisualMapperV2, test.object, test.destinationConfig)
			if test.wantErr != "" {
				assert.EqualError(t, err, test.wantErr)
				assert.Empty(t, flow)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.want, flow)
		})
	}
}

func TestCheckCreatable(t *testing.T) {
	t.Parallel()

	refusal := `destination api type "CUSTOMERIO": customerio destinations create destination-specific connections only; add destination_config.object (an existing JSON mapper connection to this destination can be imported and updated, not created)`
	tests := []struct {
		name    string
		apiType string
		flow    Flow
		wantErr string
	}{
		{name: "a customer.io destination-specific connection", apiType: "CUSTOMERIO", flow: FlowDestinationSpecific},
		{name: "a customer.io audience destination-specific connection", apiType: "CUSTOMERIO_AUDIENCE", flow: FlowDestinationSpecific},
		{name: "a json mapper connection elsewhere", apiType: "WEBHOOK", flow: FlowJSONMapper},
		{name: "a legacy customer.io json mapper connection", apiType: "CUSTOMERIO", flow: FlowJSONMapper, wantErr: refusal},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := CheckCreatable(test.apiType, test.flow)
			if test.wantErr != "" {
				assert.EqualError(t, err, test.wantErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}
