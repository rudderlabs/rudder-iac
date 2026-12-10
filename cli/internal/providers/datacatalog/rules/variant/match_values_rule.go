package variant

import (
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog/localcatalog"
)

// FromV0 normalises V0 variants for CheckMatchValues.
func FromV0(variants localcatalog.Variants) []MatchedVariant {
	matched := make([]MatchedVariant, 0, len(variants))
	for _, v := range variants {
		m := MatchedVariant{Discriminator: v.Discriminator}
		for _, c := range v.Cases {
			m.Matches = append(m.Matches, c.Match)
		}
		matched = append(matched, m)
	}
	return matched
}

// FromV1 normalises V1 variants for CheckMatchValues.
func FromV1(variants localcatalog.VariantsV1) []MatchedVariant {
	matched := make([]MatchedVariant, 0, len(variants))
	for _, v := range variants {
		m := MatchedVariant{Discriminator: v.Discriminator}
		for _, c := range v.Cases {
			m.Matches = append(m.Matches, c.Match)
		}
		matched = append(matched, m)
	}
	return matched
}
