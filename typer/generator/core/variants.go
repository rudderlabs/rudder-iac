package core

import (
	"fmt"
	"sort"

	"github.com/rudderlabs/rudder-iac/typer/plan"
)

// CheckVariantKeys rejects a rule or custom type whose variants cannot be
// generated independently. With more than one variant, the generators emit one
// type per variant and merge their properties into a single payload, so a key
// that two variants (or a variant and the base schema) both define would become
// a duplicate field or two fields with conflicting types. Failing here is
// better than emitting code that does not compile or silently drops a field.
//
// A single variant is never checked: its case and default schemas are merged
// with the base schema inside each case type, which tolerates overlap.
func CheckVariantKeys(where string, base *plan.ObjectSchema, variants []plan.Variant) error {
	if len(variants) < 2 {
		return nil
	}

	owner := make(map[string]int) // property key -> index of the variant that defines it
	discriminators := make(map[string]bool, len(variants))
	for _, v := range variants {
		discriminators[v.Discriminator] = true
	}

	for i, v := range variants {
		for _, key := range VariantKeys(&v) {
			if prev, ok := owner[key]; ok && prev != i {
				return fmt.Errorf(
					"%s: property %q is defined by variant %q and variant %q; variants must not share properties",
					where, key, variants[prev].Discriminator, v.Discriminator)
			}
			owner[key] = i

			if base == nil || discriminators[key] {
				continue
			}
			if _, inBase := base.Properties[key]; inBase {
				return fmt.Errorf(
					"%s: property %q is defined by the base schema and by variant %q; variants must not redefine base properties",
					where, key, v.Discriminator)
			}
		}
	}
	return nil
}

// VariantKeys returns the sorted property keys one variant owns: its
// discriminator plus every property of its cases and default schema.
func VariantKeys(v *plan.Variant) []string {
	set := map[string]bool{v.Discriminator: true}
	for _, c := range v.Cases {
		for key := range c.Schema.Properties {
			set[key] = true
		}
	}
	if v.DefaultSchema != nil {
		for key := range v.DefaultSchema.Properties {
			set[key] = true
		}
	}

	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// BaseKeysWithoutDiscriminators returns the base schema's property keys minus
// the discriminators of the given variants, sorted. These are the properties a
// multi-variant payload carries directly, outside any variant type.
func BaseKeysWithoutDiscriminators(base *plan.ObjectSchema, variants []plan.Variant) []string {
	if base == nil {
		return nil
	}
	skip := make(map[string]bool, len(variants))
	for _, v := range variants {
		skip[v.Discriminator] = true
	}

	var keys []string
	for key := range base.Properties {
		if !skip[key] {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}
