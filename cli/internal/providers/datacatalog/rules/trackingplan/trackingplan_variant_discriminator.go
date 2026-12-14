package trackingplan

import (
	"fmt"

	prules "github.com/rudderlabs/rudder-iac/cli/internal/provider/rules"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog/localcatalog"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog/rules/variant"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

// NewTrackingPlanVariantDiscriminatorRule warns rather than fails: specs written before
// these checks may break them and have to keep applying.
func NewTrackingPlanVariantDiscriminatorRule() rules.Rule {
	return prules.NewTypedRule(
		"datacatalog/tracking-plans/variant-discriminator",
		rules.Warning,
		"a variant discriminator should be required, and match values should satisfy its rules",
		rules.Examples{},
		prules.NewSemanticPatternValidator(
			prules.LegacyVersionPatterns(localcatalog.KindTrackingPlans),
			func(_ string, _ string, _ map[string]any, spec localcatalog.TrackingPlan, graph *resources.Graph) []rules.ValidationResult {
				var results []rules.ValidationResult
				for i, item := range spec.Rules {
					var optional []string
					for _, prop := range item.Properties {
						if !prop.Required {
							optional = append(optional, prop.Ref)
						}
					}
					var (
						variants = variant.FromV0(item.Variants)
						path     = fmt.Sprintf("/rules/%d", i)
					)
					results = append(results, variant.CheckOptionalDiscriminators(variants, optional, path)...)
					results = append(results, variant.CheckMatchValues(variants, path, graph)...)
				}
				return results
			},
		),
		prules.NewSemanticPatternValidator(
			prules.V1VersionPatterns(localcatalog.KindTrackingPlansV1),
			func(_ string, _ string, _ map[string]any, spec localcatalog.TrackingPlanV1, graph *resources.Graph) []rules.ValidationResult {
				var results []rules.ValidationResult
				for i, item := range spec.Rules {
					var optional []string
					for _, prop := range item.Properties {
						if !prop.Required {
							optional = append(optional, prop.Property)
						}
					}
					var (
						variants = variant.FromV1(item.Variants)
						path     = fmt.Sprintf("/rules/%d", i)
					)
					results = append(results, variant.CheckOptionalDiscriminators(variants, optional, path)...)
					results = append(results, variant.CheckMatchValues(variants, path, graph)...)
				}
				return results
			},
		),
	)
}
