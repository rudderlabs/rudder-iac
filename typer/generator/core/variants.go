package core

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/rudderlabs/rudder-iac/typer/plan"
)

// CheckVariantKeys rejects a rule or custom type whose variants cannot be
// generated independently. With more than one variant, the generators emit one
// type per variant and merge their properties into a single payload.
//
// Two variants may list the same property: the control plane and Rudder CLI
// accept it, and each variant's case type keeps its own field for it, so each
// case enforces its own requiredness. The plan carries no property ID, so the
// same property means the same key with the same definition (types, item types
// and config). The check fails when
//   - two variants list a key with different definitions, because the merged
//     payload would hold one value of two incompatible types;
//   - a variant lists another variant's discriminator, because the discriminator
//     is fixed per case of its own variant;
//   - a variant lists a base property that is not a discriminator, because the
//     base properties live on the wrapper and would duplicate the field.
//
// A single variant is never checked: its case and default schemas are merged
// with the base schema inside each case type, which tolerates overlap.
func CheckVariantKeys(where string, base *plan.ObjectSchema, variants []plan.Variant) error {
	if len(variants) < 2 {
		return nil
	}

	var (
		owner          = make(map[string]int)           // property key -> index of the first variant that lists it
		definition     = make(map[string]plan.Property) // property key -> definition from that variant
		discriminators = make(map[string]bool, len(variants))
	)
	for _, v := range variants {
		discriminators[v.Discriminator] = true
	}

	for i, v := range variants {
		for _, key := range VariantKeys(&v) {
			prev, seen := owner[key]
			if seen && prev != i {
				if discriminators[key] {
					return fmt.Errorf(
						"%s: property %q is defined by variant %q and variant %q; a discriminator cannot also be a case property of another variant",
						where, key, variants[prev].Discriminator, v.Discriminator)
				}
				if !allSameDefinition(definition[key], variantProperties(&v, key)) {
					return fmt.Errorf(
						"%s: property %q is defined by variant %q and variant %q with different types; variants may share a property only when its definition is identical",
						where, key, variants[prev].Discriminator, v.Discriminator)
				}
			}
			if !seen {
				owner[key] = i
				definition[key] = variantProperties(&v, key)[0]
			}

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

// variantProperties returns the definitions of key in every case and default
// schema of v that lists it, or one zero value when none does. The discriminator
// has no entry in the case schemas, so it yields the zero value, which only the
// discriminator check above reaches.
func variantProperties(v *plan.Variant, key string) []plan.Property {
	var props []plan.Property
	for _, c := range v.Cases {
		if ps, ok := c.Schema.Properties[key]; ok {
			props = append(props, ps.Property)
		}
	}
	if v.DefaultSchema != nil {
		if ps, ok := v.DefaultSchema.Properties[key]; ok {
			props = append(props, ps.Property)
		}
	}
	if len(props) == 0 {
		return []plan.Property{{}}
	}
	return props
}

func allSameDefinition(want plan.Property, got []plan.Property) bool {
	for _, p := range got {
		if !sameDefinition(want, p) {
			return false
		}
	}
	return true
}

// sameDefinition reports whether two properties have the same shape. The
// description is documentation only and does not change the generated type.
func sameDefinition(a, b plan.Property) bool {
	return reflect.DeepEqual(a.Types, b.Types) &&
		reflect.DeepEqual(a.ItemTypes, b.ItemTypes) &&
		reflect.DeepEqual(a.Config, b.Config)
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

// SharedKeys returns the sorted property keys that more than one variant
// lists. CheckVariantKeys has already ensured they share one definition.
func SharedKeys(variants []plan.Variant) []string {
	count := make(map[string]int)
	for i := range variants {
		for _, key := range VariantKeys(&variants[i]) {
			count[key]++
		}
	}

	var keys []string
	for key, n := range count {
		if n > 1 {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

// WithSharedKeysNote appends to comment a sentence that says how a multi-variant
// payload resolves the keys several variants list. Platforms whose payload
// merges the variants at serialization time (Kotlin, Swift) need it, because
// the rule is not visible in the field types. It returns comment unchanged when
// no key is shared.
func WithSharedKeysNote(comment string, variants []plan.Variant) string {
	shared := SharedKeys(variants)
	if len(shared) == 0 {
		return comment
	}

	quoted := make([]string, len(shared))
	for i, key := range shared {
		quoted[i] = fmt.Sprintf("%q", key)
	}
	note := fmt.Sprintf(
		"Several variants list %s. Each variant keeps its own field, and the serialized properties take the value of the later variant when both set it; a missing value never overwrites a present one.",
		strings.Join(quoted, ", "))
	if comment == "" {
		return note
	}
	return comment + ". " + note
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
