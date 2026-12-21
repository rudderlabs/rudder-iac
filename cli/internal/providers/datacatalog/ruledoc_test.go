package datacatalog_test

import (
	"strings"
	"testing"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/datacatalog"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/docs"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/docs/docstest"
	"github.com/rudderlabs/rudder-iac/cli/internal/varsubst"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestProviderRuleDocs runs the provider's authored fragments through the real
// docs generator together with its live rules, asserting every rule resolves
// and passes the DocumentedRules validation invariants.
func TestProviderRuleDocs(t *testing.T) {
	p := datacatalog.New(&MockCategoryCatalog{})

	syntactic := p.SyntacticRules()
	semantic := p.SemanticRules()

	doc, verrs := docs.Generate(syntactic, semantic, p.RuleDocEntries(), "test", "2026-06-03T00:00:00Z")
	assert.Empty(t, verrs, "expected no validation errors, got: %v", verrs)
	require.Len(t, doc.Rules, len(syntactic)+len(semantic))

	// The variant discriminator fragments also run as projects, so they cannot
	// drift from what validate reports. The older fragments do not all load yet.
	var examples int
	for _, entry := range p.RuleDocEntries() {
		if !strings.HasSuffix(entry.RuleID, "/variant-discriminator") {
			continue
		}
		for _, behaviour := range entry.MatchBehavior {
			examples += len(behaviour.Valid) + len(behaviour.Invalid)
			for _, example := range behaviour.Valid {
				t.Run(example.ExampleID, func(t *testing.T) {
					diagnostics, err := loadExample(t, example.Files)
					assert.NoError(t, err)
					assert.Empty(t, diagnostics, "unexpected diagnostics:\n%s", docstest.Describe(diagnostics))
				})
			}
			for _, example := range behaviour.Invalid {
				t.Run(example.ExampleID, func(t *testing.T) {
					diagnostics, err := loadExample(t, example.Files)
					docstest.AssertExpectedDiagnostics(t, entry.RuleID, example, diagnostics, err)
				})
			}
		}
	}
	require.NotZero(t, examples, "no rule doc example ran")
}

func loadExample(t *testing.T, files map[string]string) (validation.Diagnostics, error) {
	t.Helper()
	return docstest.LoadDiagnostics(datacatalog.New(&MockCategoryCatalog{}), files, varsubst.NewSubstitutor(nil))
}
