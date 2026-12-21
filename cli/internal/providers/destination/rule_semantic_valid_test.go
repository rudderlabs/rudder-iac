package destination

import (
	"testing"

	"github.com/stretchr/testify/assert"

	prules "github.com/rudderlabs/rudder-iac/cli/internal/provider/rules"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/accounts"
	ttypes "github.com/rudderlabs/rudder-iac/cli/internal/providers/transformations/types"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	vrules "github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

func destinationGraphResource(id, displayName string) *resources.Resource {
	return resources.NewResource(
		id,
		DestinationResourceType,
		resources.ResourceData{},
		[]string{},
		resources.WithRawData(&DestinationResource{ID: id, DisplayName: displayName}),
	)
}

func transformationGraphResource(id string) *resources.Resource {
	return resources.NewResource(
		id,
		ttypes.TransformationResourceType,
		resources.ResourceData{},
		[]string{},
	)
}

func runSemanticRule(t *testing.T, spec map[string]any, graph *resources.Graph) []vrules.ValidationResult {
	t.Helper()

	rule := NewSemanticValidRule()
	return rule.Validate(&vrules.ValidationContext{
		Spec:    spec,
		Kind:    DestinationSpecKind,
		Version: "rudder/v1",
		Graph:   graph,
	})
}

func TestSemanticValidRuleMetadata(t *testing.T) {
	t.Parallel()

	rule := NewSemanticValidRule()
	assert.Equal(t, SemanticValidRuleID, rule.ID())
	assert.Equal(t, vrules.Error, rule.Severity())
	assert.NotEmpty(t, rule.Description())
	assert.Equal(t, prules.V1VersionPatterns(DestinationSpecKind), rule.AppliesTo())
}

func TestSemanticValidRuleNoGraph(t *testing.T) {
	t.Parallel()

	results := runSemanticRule(t, validSpecMap(), nil)
	assert.Nil(t, results)
}

func TestSemanticValidRuleTransformationExists(t *testing.T) {
	t.Parallel()

	graph := resources.NewGraph()
	graph.AddResource(destinationGraphResource("webhook-prod", "Production Webhook"))
	graph.AddResource(transformationGraphResource("my-transformation"))

	spec := validSpecMap()
	spec["transformation"] = "#transformation:my-transformation"

	assert.Empty(t, runSemanticRule(t, spec, graph))
}

func TestSemanticValidRuleTransformationMissing(t *testing.T) {
	t.Parallel()

	graph := resources.NewGraph()
	graph.AddResource(destinationGraphResource("webhook-prod", "Production Webhook"))

	spec := validSpecMap()
	spec["transformation"] = "#transformation:ghost"

	assert.Equal(t, []vrules.ValidationResult{
		{
			Reference: "/spec/transformation",
			Message:   "transformation 'ghost' not found in the project",
		},
	}, runSemanticRule(t, spec, graph))
}

func TestSemanticValidRuleNoTransformationRef(t *testing.T) {
	t.Parallel()

	graph := resources.NewGraph()
	graph.AddResource(destinationGraphResource("webhook-prod", "Production Webhook"))

	assert.Empty(t, runSemanticRule(t, validSpecMap(), graph))
}

func TestSemanticValidRuleDuplicateDisplayName(t *testing.T) {
	t.Parallel()

	graph := resources.NewGraph()
	graph.AddResource(destinationGraphResource("webhook-prod", "Production Webhook"))
	graph.AddResource(destinationGraphResource("webhook-copy", "Production Webhook"))

	assert.Equal(t, []vrules.ValidationResult{
		{
			Reference: "/spec/display_name",
			Message:   "duplicate display_name 'Production Webhook' within kind 'destination'",
		},
	}, runSemanticRule(t, validSpecMap(), graph))
}

func TestSemanticValidRuleUniqueDisplayNames(t *testing.T) {
	t.Parallel()

	graph := resources.NewGraph()
	graph.AddResource(destinationGraphResource("webhook-prod", "Production Webhook"))
	graph.AddResource(destinationGraphResource("webhook-stage", "Staging Webhook"))

	assert.Empty(t, runSemanticRule(t, validSpecMap(), graph))
}

func TestSemanticValidRuleSkipsForeignRawData(t *testing.T) {
	t.Parallel()

	graph := resources.NewGraph()
	graph.AddResource(destinationGraphResource("webhook-prod", "Production Webhook"))
	// A destination-typed resource whose RawData is not *DestinationResource
	// must be skipped, not counted or panicked on.
	graph.AddResource(resources.NewResource(
		"weird",
		DestinationResourceType,
		resources.ResourceData{},
		[]string{},
		resources.WithRawData("not-a-destination"),
	))

	assert.Empty(t, runSemanticRule(t, validSpecMap(), graph))
}

func accountGraphResource(id string) *resources.Resource {
	return resources.NewResource(
		id,
		accounts.AccountResourceType,
		resources.ResourceData{},
		[]string{},
	)
}

func specWithAccount(value string) map[string]any {
	spec := validSpecMap()
	spec["config"] = map[string]any{
		"webhook_url":       "https://example.com/hook",
		"rudder_account_id": value,
	}
	return spec
}

func TestSemanticValidRuleAccountExists(t *testing.T) {
	t.Parallel()

	graph := resources.NewGraph()
	graph.AddResource(destinationGraphResource("webhook-prod", "Production Webhook"))
	graph.AddResource(accountGraphResource("google-ads-prod"))

	assert.Empty(t, runSemanticRule(t, specWithAccount("#account:google-ads-prod"), graph))
}

// Without this, a reference to an account that has no spec passes validate and
// fails mid-apply with a bare "referred resource does not exist".
func TestSemanticValidRuleAccountMissing(t *testing.T) {
	t.Parallel()

	graph := resources.NewGraph()
	graph.AddResource(destinationGraphResource("webhook-prod", "Production Webhook"))

	results := runSemanticRule(t, specWithAccount("#account:ghost"), graph)
	assert.Equal(t, []vrules.ValidationResult{
		{
			Reference: "/spec/config/rudder_account_id",
			Message: "account 'ghost' not found in the project. Adopt it with 'rudder-cli import workspace', " +
				"or write the account's ID here instead of a reference",
		},
	}, results)
}

// A literal account id is not a reference and is nobody's to resolve.
func TestSemanticValidRuleLiteralAccountIDIsNotChecked(t *testing.T) {
	t.Parallel()

	graph := resources.NewGraph()
	graph.AddResource(destinationGraphResource("webhook-prod", "Production Webhook"))

	assert.Empty(t, runSemanticRule(t, specWithAccount("2fS9kQwPzX7rTnV4yLbH8mJcD1e"), graph))
}

// A malformed reference belongs to the syntactic rule, which reports it with
// the expected format; reporting it twice would be noise.
func TestSemanticValidRuleIgnoresMalformedAccountRef(t *testing.T) {
	t.Parallel()

	graph := resources.NewGraph()
	graph.AddResource(destinationGraphResource("webhook-prod", "Production Webhook"))

	assert.Empty(t, runSemanticRule(t, specWithAccount("#account:"), graph))
}

func definedAccountGraphResource(id, definitionName string) *resources.Resource {
	return resources.NewResource(
		id,
		accounts.AccountResourceType,
		resources.ResourceData{},
		[]string{},
		resources.WithRawData(&accounts.AccountResource{ID: id, AccountDefinitionName: definitionName}),
	)
}

func customerioAudienceSpecWithAccount(value string) map[string]any {
	spec := validSpecMap()
	spec["type"] = "customerio_audience"
	spec["definition_version"] = 2
	spec["config"] = map[string]any{"rudder_account_id": value}
	return spec
}

// The backend checks only that a linked account exists, so an account of
// another definition would pass apply and send its same-named keys to the
// destination at delivery.
func TestSemanticValidRuleAccountMustBackTheDestinationType(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		definition string
		want       []vrules.ValidationResult
	}{
		{
			name:       "the type's own account",
			definition: "DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY",
		},
		{
			name:       "a source account",
			definition: "SOURCE_POSTGRES",
			want: []vrules.ValidationResult{{
				Reference: "/spec/config/rudder_account_id",
				Message: "account 'cio' is a SOURCE_POSTGRES account of type 'postgres', " +
					"which cannot back a 'customerio_audience' destination",
			}},
		},
		{
			name:       "another destination type's account",
			definition: "DESTINATION_GOOGLE_ADWORDS_OFFLINE_CONVERSIONS_OAUTH",
			want: []vrules.ValidationResult{{
				Reference: "/spec/config/rudder_account_id",
				Message: "account 'cio' is a DESTINATION_GOOGLE_ADWORDS_OFFLINE_CONVERSIONS_OAUTH account of type " +
					"'google_adwords_offline_conversions', which cannot back a 'customerio_audience' destination",
			}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			graph := resources.NewGraph()
			graph.AddResource(definedAccountGraphResource("cio", tc.definition))

			assert.Equal(t, tc.want, runSemanticRule(t, customerioAudienceSpecWithAccount("#account:cio"), graph))
		})
	}

	// A missing account is reported once, by the existence check, and the type
	// check has nothing to compare.
	t.Run("an account not in the project", func(t *testing.T) {
		t.Parallel()

		// The CLI can create a DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY account,
		// so the message offers an account spec too.
		results := runSemanticRule(t, customerioAudienceSpecWithAccount("#account:ghost"), resources.NewGraph())
		assert.Equal(t, []vrules.ValidationResult{{
			Reference: "/spec/config/rudder_account_id",
			Message: "account 'ghost' not found in the project. Add a 'kind: account' spec with id 'ghost', " +
				"adopt it with 'rudder-cli import workspace', or write the account's ID here instead of a reference",
		}}, results)
	})

	t.Run("a literal account id", func(t *testing.T) {
		t.Parallel()

		graph := resources.NewGraph()
		graph.AddResource(definedAccountGraphResource("cio", "SOURCE_POSTGRES"))

		assert.Empty(t, runSemanticRule(t, customerioAudienceSpecWithAccount("2fS9kQwPzX7rTnV4yLbH8mJcD1e"), graph))
	})
}
