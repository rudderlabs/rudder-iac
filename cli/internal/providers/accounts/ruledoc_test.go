package accounts_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/accounts"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/docs"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/docs/docstest"
	"github.com/rudderlabs/rudder-iac/cli/internal/varsubst"
)

// TestProviderRuleDocs loads every account fragment example as a project, so
// a fragment cannot drift from what validate reports for a definition.
func TestProviderRuleDocs(t *testing.T) {
	t.Parallel()

	p := accounts.NewProvider(nil)
	syntactic, semantic := p.SyntacticRules(), p.SemanticRules()
	doc, verrs := docs.Generate(syntactic, semantic, p.RuleDocEntries(), "test", "2026-12-17T00:00:00Z")
	assert.Empty(t, verrs)
	require.Len(t, doc.Rules, len(syntactic)+len(semantic))

	var examples int
	for _, entry := range p.RuleDocEntries() {
		for _, behaviour := range entry.MatchBehavior {
			examples += len(behaviour.Valid) + len(behaviour.Invalid)
			for _, example := range behaviour.Valid {
				t.Run(example.ExampleID, func(t *testing.T) {
					t.Parallel()

					diagnostics, err := docstest.LoadDiagnostics(accounts.NewProvider(nil), example.Files, filledVarFile)
					assert.NoError(t, err)
					assert.Empty(t, diagnostics, "unexpected diagnostics:\n%s", docstest.Describe(diagnostics))
				})
			}
			for _, example := range behaviour.Invalid {
				t.Run(example.ExampleID, func(t *testing.T) {
					t.Parallel()

					diagnostics, err := docstest.LoadDiagnostics(accounts.NewProvider(nil), example.Files, filledVarFile)
					assertExpectedMessages(t, entry.RuleID, example, diagnostics, err)
				})
			}
		}
	}
	require.NotZero(t, examples, "no rule doc example ran")
}

// assertExpectedMessages requires each expected diagnostic's message from the
// documented rule. docstest.AssertExpectedDiagnostics would also resolve each
// reference against the file, which cannot work here: most account examples
// document a missing key, and a pointer to a key the file lacks has no position.
func assertExpectedMessages(t *testing.T, ruleID string, example docs.InvalidExample, diagnostics validation.Diagnostics, loadErr error) {
	t.Helper()

	assert.Error(t, loadErr)
	assert.Len(t, diagnostics, len(example.ExpectedDiagnostics), "diagnostics:\n%s", docstest.Describe(diagnostics))
	for _, expected := range example.ExpectedDiagnostics {
		assert.True(t, slices.ContainsFunc(diagnostics, func(d validation.Diagnostic) bool {
			return d.RuleID == ruleID && d.File == expected.File &&
				d.Severity.String() == expected.Severity && strings.Contains(d.Message, expected.MessageContains)
		}), "expected %+v, got:\n%s", expected, docstest.Describe(diagnostics))
	}
}

// filledVarFile stands in for the var file validate is given: every variable
// resolves.
var filledVarFile = varsubst.NewSubstitutor(anyVariable{})

type anyVariable struct{}

func (anyVariable) Resolve(string) (string, bool) {
	return "fake-variable-value", true
}
