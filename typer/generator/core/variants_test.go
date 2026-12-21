package core_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/typer/generator/core"
	"github.com/rudderlabs/rudder-iac/typer/plan"
)

func stringProp(name string) plan.Property {
	return plan.Property{Name: name, Types: []plan.PropertyType{plan.PrimitiveTypeString}}
}

func variantOf(discriminator string, caseKeys ...string) plan.Variant {
	props := map[string]plan.PropertySchema{}
	for _, k := range caseKeys {
		props[k] = plan.PropertySchema{Property: stringProp(k)}
	}
	return plan.Variant{
		Discriminator: discriminator,
		Cases:         []plan.VariantCase{{Match: []any{"a"}, Schema: plan.ObjectSchema{Properties: props}}},
	}
}

func withProp(v plan.Variant, key string, ps plan.PropertySchema) plan.Variant {
	v.Cases[0].Schema.Properties[key] = ps
	return v
}

// twoCases returns a variant whose cases define key as a string in one and an
// integer in the other.
func twoCases(discriminator, key string) plan.Variant {
	v := variantOf(discriminator, key)
	v.Cases = append(v.Cases, plan.VariantCase{Match: []any{"b"}, Schema: plan.ObjectSchema{Properties: map[string]plan.PropertySchema{
		key: {Property: plan.Property{Name: key, Types: []plan.PropertyType{plan.PrimitiveTypeInteger}}},
	}}})
	return v
}

func withDescription(p plan.Property, d string) plan.Property {
	p.Description = d
	return p
}

func withEnum(p plan.Property, values ...any) plan.Property {
	p.Config = &plan.PropertyConfig{Enum: values}
	return p
}

func TestCheckVariantKeys(t *testing.T) {
	tests := []struct {
		name       string
		variants   []plan.Variant
		wantShared []string
		wantErr    string
	}{
		{
			name:     "single variant is never checked",
			variants: []plan.Variant{variantOf("kind", "shared")},
		},
		{
			name:     "disjoint variants",
			variants: []plan.Variant{variantOf("device", "os"), variantOf("tier", "seats")},
		},
		{
			name:       "two variants share the same property",
			variants:   []plan.Variant{variantOf("device", "x", "y", "only_device"), variantOf("tier", "y", "x")},
			wantShared: []string{"x", "y"},
		},
		{
			name: "shared property differs only in requiredness and description",
			variants: []plan.Variant{
				withProp(variantOf("device"), "x", plan.PropertySchema{Property: stringProp("x"), Required: true}),
				withProp(variantOf("tier"), "x", plan.PropertySchema{Property: withDescription(stringProp("x"), "other")}),
			},
			wantShared: []string{"x"},
		},
		{
			name: "same key with different types",
			variants: []plan.Variant{
				variantOf("device", "x"),
				withProp(variantOf("tier"), "x", plan.PropertySchema{Property: plan.Property{
					Name: "x", Types: []plan.PropertyType{plan.PrimitiveTypeInteger},
				}}),
			},
			wantErr: `property "x" is defined by variant "device" and variant "tier" with different types`,
		},
		{
			name: "same key with different enum config",
			variants: []plan.Variant{
				withProp(variantOf("device"), "x", plan.PropertySchema{Property: withEnum(stringProp("x"), "a")}),
				withProp(variantOf("tier"), "x", plan.PropertySchema{Property: withEnum(stringProp("x"), "b")}),
			},
			wantErr: `property "x" is defined by variant "device" and variant "tier" with different types`,
		},
		{
			name:     "two definitions in the first variant, one in the second",
			variants: []plan.Variant{twoCases("device", "x"), variantOf("tier", "x")},
			wantErr:  `property "x" is defined by variant "device" and variant "tier" with different types`,
		},
		{
			name:     "two definitions in the second variant, one in the first",
			variants: []plan.Variant{variantOf("tier", "x"), twoCases("device", "x")},
			wantErr:  `property "x" is defined by variant "tier" and variant "device" with different types`,
		},
		{
			name:     "case property is another variant's discriminator",
			variants: []plan.Variant{variantOf("device", "tier"), variantOf("tier", "seats")},
			wantErr:  `property "tier" is defined by variant "device" and variant "tier"; a discriminator cannot also be a case property`,
		},
		{
			name:     "variants share a discriminator",
			variants: []plan.Variant{variantOf("device", "a"), variantOf("device", "b")},
			wantErr:  `property "device" is defined by variant "device" and variant "device"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shared, err := core.CheckVariantKeys("event \"E\"", tt.variants)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantShared, shared)
		})
	}
}

func TestWithSharedKeysNote(t *testing.T) {
	assert.Equal(t, "Checkout", core.WithSharedKeysNote("Checkout", nil))
	assert.Equal(t,
		`Several variants list "x". Each variant keeps its own field, and the serialized properties take the value of the later variant when both set it; a missing value never overwrites a present one.`,
		core.WithSharedKeysNote("", []string{"x"}))
	assert.Contains(t, core.WithSharedKeysNote("Checkout", []string{"x", "y"}), `Checkout. Several variants list "x", "y".`)
}
