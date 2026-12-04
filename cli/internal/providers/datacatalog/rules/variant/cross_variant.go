package variant

import (
	"fmt"
	"slices"

	"github.com/rudderlabs/rudder-iac/cli/internal/provider/rules/funcs"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

// variantRef is a property reference listed in a variant case or default,
// normalised across the V0 ($ref) and V1 (property) spec shapes.
type variantRef struct {
	ref string
	// pointer is the JSON pointer of the reference field in the spec.
	pointer string
}

// variantShape is the version-independent view of one variant that the
// cross-variant checks need.
type variantShape struct {
	discriminator string
	// discriminatorPointer is the JSON pointer of the discriminator field.
	discriminatorPointer string
	refs                 []variantRef
}

// validateCrossVariant checks rules that only apply when a parent has more
// than one variant. Duplicate discriminators and name collisions are reported
// on the later variant, so the earlier one stays the reference.
func validateCrossVariant(shapes []variantShape, graph *resources.Graph) []rules.ValidationResult {
	if len(shapes) < 2 {
		return nil
	}

	var results []rules.ValidationResult
	results = append(results, checkDuplicateDiscriminators(shapes)...)
	results = append(results, checkPropertyNameCollisions(shapes, graph)...)
	results = append(results, checkForeignDiscriminators(shapes)...)
	return results
}

// checkDuplicateDiscriminators rejects two variants that switch on the same
// property, since the control plane could not tell which one applies.
func checkDuplicateDiscriminators(shapes []variantShape) []rules.ValidationResult {
	var (
		results []rules.ValidationResult
		seen    = make(map[string]int)
	)

	for i, s := range shapes {
		first, ok := seen[s.discriminator]
		if !ok {
			seen[s.discriminator] = i
			continue
		}
		results = append(results, rules.ValidationResult{
			Reference: s.discriminatorPointer,
			Message:   fmt.Sprintf("discriminator '%s' is already used by variant %d, each variant needs its own discriminator", s.discriminator, first),
		})
	}
	return results
}

// checkPropertyNameCollisions reports two different property refs in different
// variants that resolve to the same property name, like the control plane does.
// The discriminator counts as a property of its variant. The same ref in two
// variants is allowed, because the control plane keys properties by id.
func checkPropertyNameCollisions(shapes []variantShape, graph *resources.Graph) []rules.ValidationResult {
	type owner struct {
		ref     string
		variant int
	}

	var (
		results []rules.ValidationResult
		byName  = make(map[string][]owner)
	)

	for i, s := range shapes {
		listings := append([]variantRef{{ref: s.discriminator, pointer: s.discriminatorPointer}}, s.refs...)

		for _, r := range listings {
			name, ok := resolvePropertyName(r.ref, graph)
			if !ok {
				continue
			}

			// Every owner is kept, so the result does not depend on variant order.
			k := slices.IndexFunc(byName[name], func(prev owner) bool {
				return prev.variant != i && prev.ref != r.ref
			})
			var conflict owner
			if k >= 0 {
				conflict = byName[name][k]
			}
			byName[name] = append(byName[name], owner{ref: r.ref, variant: i})
			if k < 0 {
				continue
			}
			results = append(results, rules.ValidationResult{
				Reference: r.pointer,
				Message:   fmt.Sprintf("property '%s' has the same name '%s' as '%s' in variant %d, rename or remove one of them", r.ref, name, conflict.ref, conflict.variant),
			})
		}
	}
	return results
}

// checkForeignDiscriminators rejects a variant that lists another variant's
// discriminator in its cases or default. A variant may list its own.
func checkForeignDiscriminators(shapes []variantShape) []rules.ValidationResult {
	var results []rules.ValidationResult

	for i, owner := range shapes {
		for j, other := range shapes {
			if j == i {
				continue
			}
			for _, r := range other.refs {
				if r.ref != owner.discriminator {
					continue
				}
				results = append(results, rules.ValidationResult{
					Reference: r.pointer,
					Message:   fmt.Sprintf("variant %d lists '%s', the discriminator of variant %d, remove it from this variant", j, r.ref, i),
				})
			}
		}
	}
	return results
}

func resolvePropertyName(ref string, graph *resources.Graph) (string, bool) {
	resourceType, localID, err := funcs.ParseURNRef(ref)
	if err != nil {
		return "", false
	}

	resource, exists := graph.GetResource(resources.URN(localID, resourceType))
	if !exists {
		return "", false
	}

	name, ok := resource.Data()["name"].(string)
	return name, ok && name != ""
}
