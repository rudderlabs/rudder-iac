package variant

import (
	"testing"

	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
	"github.com/stretchr/testify/assert"
)

func TestCheckMatchValues(t *testing.T) {
	graph := resources.NewGraph()
	graph.AddResource(resources.NewResource("tier", "property", resources.ResourceData{
		"type": "string", "config": map[string]any{"enum": []any{"gold"}},
	}, nil))
	graph.AddResource(resources.NewResource("code", "property", resources.ResourceData{
		"type": "string", "config": map[string]any{"pattern": "^[A-Z]{2}$", "max_length": 2},
	}, nil))

	results := CheckMatchValues([]MatchedVariant{
		{Discriminator: "#property:tier", Matches: [][]any{{"gold", "silver"}}},
		{Discriminator: "#property:code", Matches: [][]any{{"US"}, {"usa"}}},
	}, "/rules/0", graph)

	assert.Equal(t, []rules.ValidationResult{
		{Reference: "/rules/0/variants/0/cases/0/match/1", Message: "match value 'silver' is not one of the enum values [gold], so no valid event matches it"},
		{Reference: "/rules/0/variants/1/cases/1/match/0", Message: "match value 'usa' does not match the pattern ^[A-Z]{2}$, so no valid event matches it"},
	}, results)
}

func TestCheckOptionalDiscriminators(t *testing.T) {
	results := CheckOptionalDiscriminators([]MatchedVariant{
		{Discriminator: "#property:tier"},
		{Discriminator: "#property:code"},
	}, []string{"#property:code"}, "/rules/0")

	assert.Equal(t, []rules.ValidationResult{
		{Reference: "/rules/0/variants/1/discriminator", Message: "discriminator property is not marked required: true, so no case or default applies when it is missing"},
	}, results)
}
