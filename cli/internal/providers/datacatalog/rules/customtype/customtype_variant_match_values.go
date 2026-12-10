package customtype

import (
	"fmt"

	prules "github.com/rudderlabs/rudder-iac/cli/internal/provider/rules"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog/localcatalog"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog/rules/variant"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

// NewCustomTypeVariantMatchValuesRule warns rather than fails: specs written before
// this check may hold such values and have to keep applying.
func NewCustomTypeVariantMatchValuesRule() rules.Rule {
	return prules.NewTypedRule(
		"datacatalog/custom-types/variant-match-values",
		rules.Warning,
		"variant match values should satisfy the rules of the discriminator property",
		rules.Examples{},
		prules.NewSemanticPatternValidator(
			prules.LegacyVersionPatterns(localcatalog.KindCustomTypes),
			func(_ string, _ string, _ map[string]any, spec localcatalog.CustomTypeSpec, graph *resources.Graph) []rules.ValidationResult {
				var results []rules.ValidationResult
				for i, item := range spec.Types {
					results = append(results, variant.CheckMatchValues(
						variant.FromV0(item.Variants), fmt.Sprintf("/types/%d", i), graph,
					)...)
				}
				return results
			},
		),
		prules.NewSemanticPatternValidator(
			prules.V1VersionPatterns(localcatalog.KindCustomTypes),
			func(_ string, _ string, _ map[string]any, spec localcatalog.CustomTypeSpecV1, graph *resources.Graph) []rules.ValidationResult {
				var results []rules.ValidationResult
				for i, item := range spec.Types {
					results = append(results, variant.CheckMatchValues(
						variant.FromV1(item.Variants), fmt.Sprintf("/types/%d", i), graph,
					)...)
				}
				return results
			},
		),
	)
}
