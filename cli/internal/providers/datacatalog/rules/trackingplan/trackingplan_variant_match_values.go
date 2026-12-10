package trackingplan

import (
	"fmt"

	prules "github.com/rudderlabs/rudder-iac/cli/internal/provider/rules"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog/localcatalog"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog/rules/variant"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

// NewTrackingPlanVariantMatchValuesRule warns rather than fails: specs written before
// this check may hold such values and have to keep applying.
func NewTrackingPlanVariantMatchValuesRule() rules.Rule {
	return prules.NewTypedRule(
		"datacatalog/tracking-plans/variant-match-values",
		rules.Warning,
		"variant match values should satisfy the rules of the discriminator property",
		rules.Examples{},
		prules.NewSemanticPatternValidator(
			prules.LegacyVersionPatterns(localcatalog.KindTrackingPlans),
			func(_ string, _ string, _ map[string]any, spec localcatalog.TrackingPlan, graph *resources.Graph) []rules.ValidationResult {
				var results []rules.ValidationResult
				for i, item := range spec.Rules {
					results = append(results, variant.CheckMatchValues(
						variant.FromV0(item.Variants), fmt.Sprintf("/rules/%d", i), graph,
					)...)
				}
				return results
			},
		),
		prules.NewSemanticPatternValidator(
			prules.V1VersionPatterns(localcatalog.KindTrackingPlansV1),
			func(_ string, _ string, _ map[string]any, spec localcatalog.TrackingPlanV1, graph *resources.Graph) []rules.ValidationResult {
				var results []rules.ValidationResult
				for i, item := range spec.Rules {
					results = append(results, variant.CheckMatchValues(
						variant.FromV1(item.Variants), fmt.Sprintf("/rules/%d", i), graph,
					)...)
				}
				return results
			},
		),
	)
}
