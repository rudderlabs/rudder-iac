package variant

import (
	"testing"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog/localcatalog"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func v1Variant(discriminator string, props ...localcatalog.PropertyReferenceV1) localcatalog.VariantV1 {
	return localcatalog.VariantV1{
		Type:          "discriminator",
		Discriminator: discriminator,
		Cases: []localcatalog.VariantCaseV1{{
			DisplayName: "Case",
			Match:       []any{"a"},
			Properties:  props,
		}},
	}
}

func multiVariantGraph() *resources.Graph {
	graph := resources.NewGraph()
	graph.AddResource(propertyResourceWithType("method", "method", "string"))
	graph.AddResource(propertyResourceWithType("plan", "plan", "string"))
	graph.AddResource(propertyResourceWithType("email", "email", "string"))
	graph.AddResource(propertyResourceWithType("email_alt", "email", "string"))
	graph.AddResource(propertyResourceWithType("method_alt", "method", "string"))
	graph.AddResource(propertyResourceWithType("coupon", "coupon", "string"))
	return graph
}

var multiVariantOwn = []string{"#property:method", "#property:plan"}

func TestValidateVariantSemanticV1_MultipleVariants(t *testing.T) {
	t.Parallel()

	t.Run("two variants on distinct discriminators are valid", func(t *testing.T) {
		t.Parallel()

		variants := localcatalog.VariantsV1{
			v1Variant("#property:method", localcatalog.PropertyReferenceV1{Property: "#property:email"}),
			v1Variant("#property:plan", localcatalog.PropertyReferenceV1{Property: "#property:coupon"}),
		}

		results := ValidateVariantSemanticV1(variants, multiVariantOwn, multiVariantOwn, "/rules/0", multiVariantGraph())
		assert.Empty(t, results)
	})

	t.Run("same property id in two variants is valid", func(t *testing.T) {
		t.Parallel()

		variants := localcatalog.VariantsV1{
			v1Variant("#property:method", localcatalog.PropertyReferenceV1{Property: "#property:email"}),
			v1Variant("#property:plan", localcatalog.PropertyReferenceV1{Property: "#property:email"}),
		}

		results := ValidateVariantSemanticV1(variants, multiVariantOwn, multiVariantOwn, "/rules/0", multiVariantGraph())
		assert.Empty(t, results)
	})

	t.Run("duplicate discriminator is reported on the later variant", func(t *testing.T) {
		t.Parallel()

		variants := localcatalog.VariantsV1{
			v1Variant("#property:method", localcatalog.PropertyReferenceV1{Property: "#property:email"}),
			v1Variant("#property:method", localcatalog.PropertyReferenceV1{Property: "#property:coupon"}),
		}

		results := ValidateVariantSemanticV1(variants, multiVariantOwn, multiVariantOwn, "/rules/0", multiVariantGraph())
		require.Len(t, results, 1)
		assert.Equal(t, "/rules/0/variants/1/discriminator", results[0].Reference)
		assert.Contains(t, results[0].Message, "already used by variant 0")
	})

	t.Run("different refs with the same property name collide", func(t *testing.T) {
		t.Parallel()

		variants := localcatalog.VariantsV1{
			v1Variant("#property:method", localcatalog.PropertyReferenceV1{Property: "#property:email"}),
			v1Variant("#property:plan", localcatalog.PropertyReferenceV1{Property: "#property:email_alt"}),
		}

		results := ValidateVariantSemanticV1(variants, multiVariantOwn, multiVariantOwn, "/rules/0", multiVariantGraph())
		require.Len(t, results, 1)
		assert.Equal(t, "/rules/0/variants/1/cases/0/properties/0/property", results[0].Reference)
		assert.Contains(t, results[0].Message, "same name 'email'")
	})

	t.Run("discriminator collides by name with a property of another variant", func(t *testing.T) {
		t.Parallel()

		variants := localcatalog.VariantsV1{
			v1Variant("#property:method", localcatalog.PropertyReferenceV1{Property: "#property:coupon"}),
			v1Variant("#property:plan", localcatalog.PropertyReferenceV1{Property: "#property:method_alt"}),
		}

		results := ValidateVariantSemanticV1(variants, multiVariantOwn, multiVariantOwn, "/rules/0", multiVariantGraph())
		require.Len(t, results, 1)
		assert.Equal(t, "/rules/0/variants/1/cases/0/properties/0/property", results[0].Reference)
		assert.Contains(t, results[0].Message, "same name 'method'")
	})

	t.Run("name collision is reported whatever the variant order", func(t *testing.T) {
		t.Parallel()

		twoInOne := v1Variant("#property:method",
			localcatalog.PropertyReferenceV1{Property: "#property:email"},
			localcatalog.PropertyReferenceV1{Property: "#property:email_alt"},
		)
		single := v1Variant("#property:plan", localcatalog.PropertyReferenceV1{Property: "#property:email"})

		for name, variants := range map[string]localcatalog.VariantsV1{
			"owner first": {twoInOne, single},
			"owner last":  {single, twoInOne},
		} {
			results := ValidateVariantSemanticV1(variants, multiVariantOwn, multiVariantOwn, "/rules/0", multiVariantGraph())
			assert.NotEmpty(t, results, name)
		}
	})

	t.Run("a variant listing another variant's discriminator is rejected", func(t *testing.T) {
		t.Parallel()

		variants := localcatalog.VariantsV1{
			v1Variant("#property:method", localcatalog.PropertyReferenceV1{Property: "#property:method", Required: true}),
			v1Variant("#property:plan", localcatalog.PropertyReferenceV1{Property: "#property:method", Required: true}),
		}

		results := ValidateVariantSemanticV1(variants, multiVariantOwn, multiVariantOwn, "/rules/0", multiVariantGraph())
		require.Len(t, results, 1)
		assert.Equal(t, "/rules/0/variants/1/cases/0/properties/0/property", results[0].Reference)
		assert.Equal(t, "variant 1 lists '#property:method', the discriminator of variant 0, remove it from this variant", results[0].Message)
	})
}

func TestValidateVariantSemanticV0_MultipleVariants(t *testing.T) {
	t.Parallel()

	v0 := func(discriminator string, refs ...string) localcatalog.Variant {
		props := make([]localcatalog.PropertyReference, 0, len(refs))
		for _, r := range refs {
			props = append(props, localcatalog.PropertyReference{Ref: r})
		}
		return localcatalog.Variant{
			Type:          "discriminator",
			Discriminator: discriminator,
			Cases:         []localcatalog.VariantCase{{DisplayName: "Case", Match: []any{"a"}, Properties: props}},
		}
	}

	t.Run("two variants on distinct discriminators are valid", func(t *testing.T) {
		t.Parallel()

		variants := localcatalog.Variants{
			v0("#property:method", "#property:email"),
			v0("#property:plan", "#property:coupon"),
		}

		results := ValidateVariantSemanticV0(variants, multiVariantOwn, multiVariantOwn, "/rules/0", multiVariantGraph())
		assert.Empty(t, results)
	})

	t.Run("duplicate discriminator", func(t *testing.T) {
		t.Parallel()

		variants := localcatalog.Variants{
			v0("#property:method", "#property:email"),
			v0("#property:method", "#property:coupon"),
		}

		results := ValidateVariantSemanticV0(variants, multiVariantOwn, multiVariantOwn, "/rules/0", multiVariantGraph())
		require.Len(t, results, 1)
		assert.Equal(t, "/rules/0/variants/1/discriminator", results[0].Reference)
	})

	t.Run("name collision across variants", func(t *testing.T) {
		t.Parallel()

		variants := localcatalog.Variants{
			v0("#property:method", "#property:email"),
			v0("#property:plan", "#property:email_alt"),
		}

		results := ValidateVariantSemanticV0(variants, multiVariantOwn, multiVariantOwn, "/rules/0", multiVariantGraph())
		require.Len(t, results, 1)
		assert.Equal(t, "/rules/0/variants/1/cases/0/properties/0/$ref", results[0].Reference)
	})
}
