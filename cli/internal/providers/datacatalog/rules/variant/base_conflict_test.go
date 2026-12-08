package variant

import (
	"testing"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog/localcatalog"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
	"github.com/stretchr/testify/assert"
)

const (
	sameNameAsBaseMessage = "property '#property:method_alt' has the same name 'method' as base property '#property:method', rename or remove one of them"
	closedObjectMessage   = "property '#property:email' is not a base property and the custom type does not allow additional properties, add it to the base properties or remove it from this variant"
)

func TestValidateVariantSemanticV1_BaseConflicts(t *testing.T) {
	t.Parallel()

	var (
		methodAlt = localcatalog.PropertyReferenceV1{Property: "#property:method_alt"}
		email     = localcatalog.PropertyReferenceV1{Property: "#property:email"}
		method    = localcatalog.PropertyReferenceV1{Property: "#property:method", Required: true}
		plan      = localcatalog.PropertyReferenceV1{Property: "#property:plan", Required: true}
	)
	withDefault := v1Variant("#property:plan", email)
	withDefault.Default = localcatalog.DefaultPropertiesV1{Properties: []localcatalog.PropertyReferenceV1{methodAlt}}

	for name, tc := range map[string]struct {
		variant  localcatalog.VariantV1
		closed   ClosedObject
		expected []rules.ValidationResult
	}{
		"case property named like a base property": {
			variant: v1Variant("#property:plan", methodAlt),
			expected: []rules.ValidationResult{{
				Reference: "/rules/0/variants/0/cases/0/properties/0/property",
				Message:   sameNameAsBaseMessage,
			}},
		},
		"default property named like a base property": {
			variant: withDefault,
			expected: []rules.ValidationResult{{
				Reference: "/rules/0/variants/0/default/properties/0/property",
				Message:   sameNameAsBaseMessage,
			}},
		},
		"the base property itself listed in a case": {
			variant: v1Variant("#property:plan", method, plan),
		},
		// the reference lookup rule reports it, so this check stays quiet
		"an unknown property on a closed object": {
			variant: v1Variant("#property:plan", localcatalog.PropertyReferenceV1{Property: "#property:missing"}),
			closed:  true,
		},
		"a new property on an open object": {
			variant: v1Variant("#property:plan", email),
		},
		"a new property on a closed object": {
			variant: v1Variant("#property:plan", email),
			closed:  true,
			expected: []rules.ValidationResult{{
				Reference: "/rules/0/variants/0/cases/0/properties/0/property",
				Message:   closedObjectMessage,
			}},
		},
		"base properties on a closed object": {
			variant: v1Variant("#property:plan", method, plan),
			closed:  true,
		},
		"a closed object reports a base name clash once": {
			variant: v1Variant("#property:plan", methodAlt),
			closed:  true,
			expected: []rules.ValidationResult{{
				Reference: "/rules/0/variants/0/cases/0/properties/0/property",
				Message:   sameNameAsBaseMessage,
			}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			results := ValidateVariantSemanticV1(localcatalog.VariantsV1{tc.variant}, multiVariantOwn, multiVariantOwn, "/rules/0", multiVariantGraph(), tc.closed)
			assert.Equal(t, tc.expected, results)
		})
	}
}

func TestValidateVariantSemanticV0_BaseConflicts(t *testing.T) {
	t.Parallel()

	variants := localcatalog.Variants{{
		Type:          "discriminator",
		Discriminator: "#property:plan",
		Cases: []localcatalog.VariantCase{{
			DisplayName: "Case",
			Match:       []any{"a"},
			Properties:  []localcatalog.PropertyReference{{Ref: "#property:method_alt"}},
		}},
		Default: []localcatalog.PropertyReference{{Ref: "#property:email"}},
	}}

	results := ValidateVariantSemanticV0(variants, multiVariantOwn, multiVariantOwn, "/rules/0", multiVariantGraph(), ClosedObject(true))
	assert.Equal(t, []rules.ValidationResult{
		{Reference: "/rules/0/variants/0/cases/0/properties/0/$ref", Message: sameNameAsBaseMessage},
		{Reference: "/rules/0/variants/0/default/0/$ref", Message: closedObjectMessage},
	}, results)
}
