package variant

import (
	"fmt"
	"slices"

	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

// ClosedObject is true when the parent of the variants is an object that does
// not allow additional properties.
type ClosedObject bool

// checkBaseConflicts rejects variant properties that no event could satisfy
// next to the base properties. It applies to a single variant too.
func checkBaseConflicts(shapes []variantShape, baseRefs []string, closed bool, graph *resources.Graph) []rules.ValidationResult {
	baseByName := make(map[string]string, len(baseRefs))
	for _, ref := range baseRefs {
		if name, ok := resolvePropertyName(ref, graph); ok {
			baseByName[name] = ref
		}
	}

	var results []rules.ValidationResult
	for _, s := range shapes {
		for _, r := range s.refs {
			if slices.Contains(baseRefs, r.ref) {
				continue
			}
			name, ok := resolvePropertyName(r.ref, graph)
			if !ok {
				continue
			}

			if baseRef, clash := baseByName[name]; clash {
				results = append(results, rules.ValidationResult{
					Reference: r.pointer,
					Message:   fmt.Sprintf("property '%s' has the same name '%s' as base property '%s', rename or remove one of them", r.ref, name, baseRef),
				})
				continue
			}

			// The control plane writes additionalProperties on the object, which
			// does not see properties declared by a case or default inside allOf.
			if closed {
				results = append(results, rules.ValidationResult{
					Reference: r.pointer,
					Message:   fmt.Sprintf("property '%s' is not a base property and the custom type does not allow additional properties, add it to the base properties or remove it from this variant", r.ref),
				})
			}
		}
	}
	return results
}
