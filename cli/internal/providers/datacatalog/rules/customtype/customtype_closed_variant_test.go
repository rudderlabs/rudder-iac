package customtype

import (
	"testing"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog/localcatalog"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
	"github.com/stretchr/testify/assert"
)

func TestCustomTypeVariants_AdditionalPropertiesDisallowed(t *testing.T) {
	t.Parallel()

	graph := resources.NewGraph()
	for _, id := range []string{"kind", "extra"} {
		graph.AddResource(resources.NewResource(id, "property", resources.ResourceData{"name": id, "type": "string"}, nil))
	}
	message := "property '#property:extra' is not a base property and the custom type does not allow additional properties, add it to the base properties or remove it from this variant"

	t.Run("legacy spec", func(t *testing.T) {
		t.Parallel()

		spec := localcatalog.CustomTypeSpec{Types: []localcatalog.CustomType{{
			Config:     map[string]any{"additionalProperties": false},
			Properties: []localcatalog.CustomTypeProperty{{Ref: "#property:kind", Required: true}},
			Variants: localcatalog.Variants{{
				Discriminator: "#property:kind",
				Cases: []localcatalog.VariantCase{{
					Properties: []localcatalog.PropertyReference{{Ref: "#property:extra"}},
				}},
			}},
		}}}

		assert.Equal(t, []rules.ValidationResult{{
			Reference: "/types/0/variants/0/cases/0/properties/0/$ref",
			Message:   message,
		}}, validateCustomTypeVariants(spec, graph))
	})

	t.Run("v1 spec", func(t *testing.T) {
		t.Parallel()

		spec := localcatalog.CustomTypeSpecV1{Types: []localcatalog.CustomTypeV1{{
			Config:     map[string]any{"additional_properties": false},
			Properties: []localcatalog.CustomTypePropertyV1{{Property: "#property:kind", Required: true}},
			Variants: localcatalog.VariantsV1{{
				Discriminator: "#property:kind",
				Cases: []localcatalog.VariantCaseV1{{
					Properties: []localcatalog.PropertyReferenceV1{{Property: "#property:extra"}},
				}},
			}},
		}}}

		assert.Equal(t, []rules.ValidationResult{{
			Reference: "/types/0/variants/0/cases/0/properties/0/property",
			Message:   message,
		}}, validateCustomTypeVariantsV1(spec, graph))
	})
}
