package variant

import (
	"fmt"

	"github.com/rudderlabs/rudder-iac/cli/internal/provider/rules/funcs"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

// variantRef is a property reference listed in a variant case or default,
// normalised across the V0 ($ref) and V1 (property) spec shapes.
type variantRef struct {
	ref      string
	required bool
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
// than one variant. Variants are evaluated in order, and a problem is
// reported on the later variant so the earlier one stays the reference.
func validateCrossVariant(shapes []variantShape, graph *resources.Graph) []rules.ValidationResult {
	if len(shapes) < 2 {
		return nil
	}

	var results []rules.ValidationResult
	results = append(results, checkDuplicateDiscriminators(shapes)...)
	results = append(results, checkPropertyNameCollisions(shapes, graph)...)
	results = append(results, checkDiscriminatorRequiredConflicts(shapes)...)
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
// variants that resolve to the same property name. The same ref in two
// variants is allowed, because the control plane keys properties by id.
func checkPropertyNameCollisions(shapes []variantShape, graph *resources.Graph) []rules.ValidationResult {
	type owner struct {
		ref     string
		variant int
	}

	var (
		results []rules.ValidationResult
		byName  = make(map[string]owner)
	)

	for i, s := range shapes {
		// A ref repeated inside one variant is reported elsewhere,
		// so each ref is looked at once per variant.
		seenInVariant := make(map[string]bool)

		for _, r := range s.refs {
			if seenInVariant[r.ref] {
				continue
			}
			seenInVariant[r.ref] = true

			name, ok := resolvePropertyName(r.ref, graph)
			if !ok {
				continue
			}

			prev, exists := byName[name]
			if !exists {
				byName[name] = owner{ref: r.ref, variant: i}
				continue
			}
			if prev.ref == r.ref || prev.variant == i {
				continue
			}
			results = append(results, rules.ValidationResult{
				Reference: r.pointer,
				Message:   fmt.Sprintf("property '%s' has the same name '%s' as '%s' in variant %d, use one property reference", r.ref, name, prev.ref, prev.variant),
			})
		}
	}
	return results
}

// checkDiscriminatorRequiredConflicts reports a variant that lists another
// variant's discriminator with a required flag its owner never uses.
func checkDiscriminatorRequiredConflicts(shapes []variantShape) []rules.ValidationResult {
	var results []rules.ValidationResult

	for i, owner := range shapes {
		ownerFlags := make(map[bool]bool)
		for _, r := range owner.refs {
			if r.ref == owner.discriminator {
				ownerFlags[r.required] = true
			}
		}
		if len(ownerFlags) == 0 {
			continue
		}

		for j, other := range shapes {
			if j == i {
				continue
			}
			for _, r := range other.refs {
				if r.ref != owner.discriminator || ownerFlags[r.required] {
					continue
				}
				results = append(results, rules.ValidationResult{
					Reference: r.pointer,
					Message:   fmt.Sprintf("discriminator '%s' of variant %d is listed here with required=%t, which conflicts with its required flag in variant %d", r.ref, i, r.required, i),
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
