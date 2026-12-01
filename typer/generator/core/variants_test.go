package core_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/typer/generator/core"
	"github.com/rudderlabs/rudder-iac/typer/plan"
)

func variantOf(discriminator string, caseKeys ...string) plan.Variant {
	props := map[string]plan.PropertySchema{}
	for _, k := range caseKeys {
		props[k] = plan.PropertySchema{Property: plan.Property{Name: k}}
	}
	return plan.Variant{
		Discriminator: discriminator,
		Cases:         []plan.VariantCase{{Match: []any{"a"}, Schema: plan.ObjectSchema{Properties: props}}},
	}
}

func baseOf(keys ...string) *plan.ObjectSchema {
	props := map[string]plan.PropertySchema{}
	for _, k := range keys {
		props[k] = plan.PropertySchema{Property: plan.Property{Name: k}}
	}
	return &plan.ObjectSchema{Properties: props}
}

func TestCheckVariantKeys(t *testing.T) {
	tests := []struct {
		name     string
		base     *plan.ObjectSchema
		variants []plan.Variant
		wantErr  string
	}{
		{
			name:     "single variant is never checked",
			base:     baseOf("kind", "shared"),
			variants: []plan.Variant{variantOf("kind", "shared")},
		},
		{
			name:     "disjoint variants",
			base:     baseOf("device", "tier", "id"),
			variants: []plan.Variant{variantOf("device", "os"), variantOf("tier", "seats")},
		},
		{
			name:     "two variants share a case property",
			base:     baseOf("device", "tier"),
			variants: []plan.Variant{variantOf("device", "x"), variantOf("tier", "x")},
			wantErr:  `property "x" is defined by variant "device" and variant "tier"`,
		},
		{
			name:     "case property is another variant's discriminator",
			base:     baseOf("device", "tier"),
			variants: []plan.Variant{variantOf("device", "tier"), variantOf("tier", "seats")},
			wantErr:  `property "tier" is defined by variant "device" and variant "tier"`,
		},
		{
			name:     "variants share a discriminator",
			base:     baseOf("device"),
			variants: []plan.Variant{variantOf("device", "a"), variantOf("device", "b")},
			wantErr:  `property "device" is defined by variant "device" and variant "device"`,
		},
		{
			name:     "case property redefines a base property",
			base:     baseOf("device", "tier", "id"),
			variants: []plan.Variant{variantOf("device", "id"), variantOf("tier", "seats")},
			wantErr:  `property "id" is defined by the base schema and by variant "device"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := core.CheckVariantKeys("event \"E\"", tt.base, tt.variants)
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestBaseKeysWithoutDiscriminators(t *testing.T) {
	got := core.BaseKeysWithoutDiscriminators(
		baseOf("device", "tier", "id", "name"),
		[]plan.Variant{variantOf("device"), variantOf("tier")},
	)
	assert.Equal(t, []string{"id", "name"}, got)
}
