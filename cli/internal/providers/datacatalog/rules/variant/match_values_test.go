package variant

import (
	"testing"

	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
	"github.com/stretchr/testify/assert"
)

func TestCheckDiscriminatorsMatchValues(t *testing.T) {
	cases := []struct {
		name         string
		propertyType string
		config       map[string]any
		match        any
		message      string
	}{
		{"value in the enum", "string", map[string]any{"enum": []any{"gold"}}, "gold", ""},
		{"value outside the enum", "string", map[string]any{"enum": []any{"gold"}}, "silver", "match value 'silver' is not one of the enum values [gold]"},
		{"number against a string enum", "string", map[string]any{"enum": []any{"1"}}, 1, "match value '1' is not one of the enum values [1]"},
		{"int against a float enum", "integer", map[string]any{"enum": []any{float64(1)}}, 1, ""},
		{"pattern", "string", map[string]any{"pattern": "^[A-Z]{2}$"}, "usa", "match value 'usa' does not match the pattern ^[A-Z]{2}$"},
		{"min length", "string", map[string]any{"min_length": float64(3)}, "us", "match value 'us' is shorter than 3 characters"},
		{"max length in camel case", "string", map[string]any{"maxLength": float64(2)}, "usa", "match value 'usa' is longer than 2 characters"},
		{"minimum", "integer", map[string]any{"minimum": float64(5)}, 4, "match value '4' is less than 5"},
		{"maximum", "integer", map[string]any{"maximum": float64(5)}, 6, "match value '6' is more than 5"},
		{"exclusive minimum", "integer", map[string]any{"exclusive_minimum": float64(5)}, 5, "match value '5' must be more than 5"},
		{"exclusive maximum", "integer", map[string]any{"exclusiveMaximum": float64(5)}, 5, "match value '5' must be less than 5"},
		{"not a multiple", "integer", map[string]any{"multiple_of": float64(2)}, 3, "match value '3' is not a multiple of 2"},
		{"fractional step", "integer", map[string]any{"multiple_of": 0.1}, 1, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			graph := resources.NewGraph()
			graph.AddResource(resources.NewResource("tier", "property", resources.ResourceData{
				"type": tc.propertyType, "config": tc.config,
			}, nil))

			results := CheckDiscriminators([]MatchedVariant{
				{Discriminator: "#property:tier", Matches: [][]any{{tc.match}}},
			}, nil, "/rules/0", graph)

			var expected []rules.ValidationResult
			if tc.message != "" {
				expected = []rules.ValidationResult{{Reference: "/rules/0/variants/0/cases/0/match/0", Message: tc.message + ", so no valid event matches it"}}
			}
			assert.Equal(t, expected, results)
		})
	}
}

func TestCheckDiscriminatorsCustomType(t *testing.T) {
	graph := resources.NewGraph()
	graph.AddResource(resources.NewResource("tier_type", "custom-type", resources.ResourceData{
		"type": "string", "config": map[string]any{"enum": []any{"gold"}},
	}, nil))
	graph.AddResource(resources.NewResource("tier", "property", resources.ResourceData{
		"type": resources.PropertyRef{URN: "custom-type:tier_type"},
	}, nil))

	results := CheckDiscriminators([]MatchedVariant{
		{Discriminator: "#property:tier", Matches: [][]any{{"silver"}}},
	}, []string{"#property:tier"}, "/rules/0", graph)

	assert.Equal(t, []rules.ValidationResult{
		{Reference: "/rules/0/variants/0/discriminator", Message: "discriminator property is not marked required: true, so no case or default applies when it is missing (typer-generated types still require it)"},
		{Reference: "/rules/0/variants/0/cases/0/match/0", Message: "match value 'silver' is not one of the enum values [gold], so no valid event matches it"},
	}, results)
}
