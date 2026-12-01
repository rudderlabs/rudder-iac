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

func withDescription(p plan.Property, d string) plan.Property {
	p.Description = d
	return p
}

func withEnum(p plan.Property, values ...any) plan.Property {
	p.Config = &plan.PropertyConfig{Enum: values}
	return p
}

func baseOf(keys ...string) *plan.ObjectSchema {
	props := map[string]plan.PropertySchema{}
	for _, k := range keys {
		props[k] = plan.PropertySchema{Property: stringProp(k)}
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
			name:     "two variants share the same property",
			base:     baseOf("device", "tier"),
			variants: []plan.Variant{variantOf("device", "x"), variantOf("tier", "x")},
		},
		{
			name: "shared property differs only in requiredness and description",
			base: baseOf("device", "tier"),
			variants: []plan.Variant{
				withProp(variantOf("device"), "x", plan.PropertySchema{Property: stringProp("x"), Required: true}),
				withProp(variantOf("tier"), "x", plan.PropertySchema{Property: withDescription(stringProp("x"), "other")}),
			},
		},
		{
			name: "same key with different types",
			base: baseOf("device", "tier"),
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
			base: baseOf("device", "tier"),
			variants: []plan.Variant{
				withProp(variantOf("device"), "x", plan.PropertySchema{Property: withEnum(stringProp("x"), "a")}),
				withProp(variantOf("tier"), "x", plan.PropertySchema{Property: withEnum(stringProp("x"), "b")}),
			},
			wantErr: `property "x" is defined by variant "device" and variant "tier" with different types`,
		},
		{
			name:     "case property is another variant's discriminator",
			base:     baseOf("device", "tier"),
			variants: []plan.Variant{variantOf("device", "tier"), variantOf("tier", "seats")},
			wantErr:  `property "tier" is defined by variant "device" and variant "tier"; a discriminator cannot also be a case property`,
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

func TestSharedKeys(t *testing.T) {
	got := core.SharedKeys([]plan.Variant{variantOf("device", "x", "y", "only_device"), variantOf("tier", "y", "x")})
	assert.Equal(t, []string{"x", "y"}, got)

	assert.Empty(t, core.SharedKeys([]plan.Variant{variantOf("device", "a"), variantOf("tier", "b")}))
}

func TestWithSharedKeysNote(t *testing.T) {
	shared := []plan.Variant{variantOf("device", "x"), variantOf("tier", "x")}
	disjoint := []plan.Variant{variantOf("device", "a"), variantOf("tier", "b")}

	assert.Equal(t, "Checkout", core.WithSharedKeysNote("Checkout", disjoint))
	assert.Equal(t,
		`Several variants list "x". Each variant keeps its own field, and the serialized properties take the value of the later variant when both set it; a missing value never overwrites a present one.`,
		core.WithSharedKeysNote("", shared))
	assert.Contains(t, core.WithSharedKeysNote("Checkout", shared), "Checkout. Several variants list")
}
