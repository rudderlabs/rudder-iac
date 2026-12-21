package destination

import (
	"fmt"

	prules "github.com/rudderlabs/rudder-iac/cli/internal/provider/rules"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/accounts"
	ttypes "github.com/rudderlabs/rudder-iac/cli/internal/providers/transformations/types"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	vrules "github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

const SemanticValidRuleID = "destination/semantic-valid"

type semanticValidRule struct{}

// NewSemanticValidRule validates cross-resource concerns: the referenced
// transformation and account exist in the project, the account's definition
// backs the destination type, and display_name is unique across all
// destinations. Envelope/config shape errors are owned by the
// syntactic rule.
func NewSemanticValidRule() vrules.Rule {
	return &semanticValidRule{}
}

func (r *semanticValidRule) ID() string {
	return SemanticValidRuleID
}

func (r *semanticValidRule) Severity() vrules.Severity {
	return vrules.Error
}

func (r *semanticValidRule) Description() string {
	return "destination transformation and account references must resolve to project resources, a referenced account must back the destination type, and display_name must be unique across destinations"
}

func (r *semanticValidRule) AppliesTo() []vrules.MatchPattern {
	return prules.V1VersionPatterns(DestinationSpecKind)
}

func (r *semanticValidRule) Examples() vrules.Examples {
	return vrules.Examples{}
}

func (r *semanticValidRule) Validate(ctx *vrules.ValidationContext) []vrules.ValidationResult {
	if !ctx.HasGraph() {
		return nil
	}

	// Decode/format failures are reported by the syntactic rule; skip quietly.
	spec, _, err := decodeDestinationSpec(ctx.Spec)
	if err != nil {
		return nil
	}

	var results []vrules.ValidationResult

	if matches := transformationRefRegex.FindStringSubmatch(spec.Transformation); len(matches) == 2 {
		transformationID := matches[1]
		urn := resources.URN(transformationID, ttypes.TransformationResourceType)
		if _, exists := ctx.Graph.GetResource(urn); !exists {
			results = append(results, vrules.ValidationResult{
				Reference: "/transformation",
				Message:   fmt.Sprintf("transformation '%s' not found in the project", transformationID),
			})
		}
	}

	// An account reference resolves against project state at apply time, which
	// would otherwise report a bare "referred resource does not exist" after
	// the plan is already running. Mirror the transformation check above.
	if accountID, isRef := accountRefID(spec.Config); isRef {
		if result, failed := validateAccountRef(ctx.Graph, accountID, spec.Type); failed {
			results = append(results, result)
		}
	}

	if spec.DisplayName != "" && countDisplayName(ctx.Graph, spec.DisplayName) > 1 {
		results = append(results, vrules.ValidationResult{
			Reference: "/display_name",
			Message:   fmt.Sprintf("duplicate display_name '%s' within kind '%s'", spec.DisplayName, DestinationSpecKind),
		})
	}

	return prefixSpecReferences(results)
}

// validateAccountRef requires the referenced account to be in the project and
// of a definition that backs this destination type. The backend checks only
// that the account exists, so an account of another definition would pass
// apply and send its same-named keys to the destination at delivery. An
// account of a definition the CLI does not register is left to the accounts
// provider, which refuses it on apply.
func validateAccountRef(graph *resources.Graph, accountID, destinationType string) (vrules.ValidationResult, bool) {
	reference := "/config/" + accountConfigKey
	account, exists := graph.GetResource(resources.URN(accountID, accounts.AccountResourceType))
	if !exists {
		message := fmt.Sprintf(
			"account '%s' not found in the project. Adopt it with 'rudder-cli import workspace', or write the account's ID here instead of a reference",
			accountID)
		// An OAuth account cannot be created from a spec, so the spec is
		// offered only where apply can create the account.
		if accounts.CanCreateFor(destinationType) {
			message = fmt.Sprintf(
				"account '%s' not found in the project. Add a 'kind: account' spec with id '%s', adopt it with 'rudder-cli import workspace', or write the account's ID here instead of a reference",
				accountID, accountID)
		}
		return vrules.ValidationResult{Reference: reference, Message: message}, true
	}
	data, ok := account.RawData().(*accounts.AccountResource)
	if !ok {
		return vrules.ValidationResult{}, false
	}
	accountType, registered := accounts.DefinitionType(data.AccountDefinitionName)
	if !registered || accounts.BacksDestinationType(data.AccountDefinitionName, destinationType) {
		return vrules.ValidationResult{}, false
	}
	return vrules.ValidationResult{
		Reference: reference,
		Message: fmt.Sprintf(
			"account '%s' is a %s account of type '%s', which cannot back a '%s' destination",
			accountID, data.AccountDefinitionName, accountType, destinationType),
	}, true
}

func countDisplayName(graph *resources.Graph, displayName string) int {
	count := 0
	for _, res := range graph.ResourcesByType(DestinationResourceType) {
		destination, ok := res.RawData().(*DestinationResource)
		if !ok {
			continue
		}
		if destination.DisplayName == displayName {
			count++
		}
	}
	return count
}
