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
//     is fixed per case of its own variant and the later variant would
//     overwrite the fixed value.
//
// A case may list a base property that is not a discriminator. The case type
// merges it with the base property and its own requiredness wins; where the
// base properties sit on a wrapper (Kotlin, Swift), the wrapper is written
// before the variants, so the case's value wins on the wire.
//
// A single variant is never checked: its case and default schemas are merged
// with the base schema inside each case type, which tolerates overlap.
func CheckVariantKeys(where string, variants []plan.Variant) ([]string, error) {
	if len(variants) < 2 {
		return nil, nil
	}

	type keyUse struct {
		first  int             // index of the first variant that lists the key
		defs   []plan.Property // every definition seen so far, from every variant
		shared bool
	}
	var (
		uses           = make(map[string]*keyUse)
		discriminators = make(map[string]bool, len(variants))
	)
	for _, v := range variants {
		discriminators[v.Discriminator] = true
	}

	for i, v := range variants {
		defs := variantDefinitions(&v)
		keys := make([]string, 0, len(defs))
		for key := range defs {
			keys = append(keys, key)
		}
		sort.Strings(keys)

		for _, key := range keys {
			use, seen := uses[key]
			if !seen {
				uses[key] = &keyUse{first: i, defs: defs[key]}
				continue
			}
			if discriminators[key] {
				return nil, fmt.Errorf(
					"%s: property %q is defined by variant %q and variant %q; a discriminator cannot also be a case property of another variant",
					where, key, variants[use.first].Discriminator, v.Discriminator)
			}
			// Every definition from both variants is compared, so the result
			// does not depend on the order of the variants.
			all := append(use.defs, defs[key]...)
			if !allSameDefinition(all) {
				return nil, fmt.Errorf(
					"%s: property %q is defined by variant %q and variant %q with different types; variants may share a property only when its definition is identical",
					where, key, variants[use.first].Discriminator, v.Discriminator)
			}
			use.defs, use.shared = all, true
		}
	}

	var shared []string
	for key, use := range uses {
		if use.shared {
			shared = append(shared, key)
		}
	}
	sort.Strings(shared)
	return shared, nil
}

// variantDefinitions returns, for every property key one variant owns, the
// definitions of that key in its cases and default schema. The discriminator
// has no definition in the case schemas, so it maps to an empty list.
func variantDefinitions(v *plan.Variant) map[string][]plan.Property {
	defs := map[string][]plan.Property{v.Discriminator: nil}
	add := func(schema *plan.ObjectSchema) {
		for key, ps := range schema.Properties {
			defs[key] = append(defs[key], ps.Property)
		}
	}
	for _, c := range v.Cases {
		add(&c.Schema)
	}
	if v.DefaultSchema != nil {
		add(v.DefaultSchema)
	}
	return defs
}

func allSameDefinition(props []plan.Property) bool {
	for _, p := range props[min(1, len(props)):] {
		if !sameDefinition(props[0], p) {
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

// WithSharedKeysNote appends to comment a sentence that says how a multi-variant
// payload resolves the keys several variants list. Platforms whose payload
// merges the variants at serialization time (Kotlin, Swift) need it, because
// the rule is not visible in the field types. It returns comment unchanged when
// no key is shared.
func WithSharedKeysNote(comment string, shared []string) string {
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
