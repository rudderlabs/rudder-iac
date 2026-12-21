package specdocs

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCodeSpanFencesBackticks(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "`plain`", code("plain"))
	assert.Equal(t, "``a`b``", code("a`b"))
	assert.Equal(t, "`` `edge ``", code("`edge"))
}

// A pipe inside a cell, even inside a code span, ends the cell unless escaped.
func TestMarkdownRowEscapesPipes(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	p := &printer{w: &buf}
	p.row(code("a|b"), "c")
	require.NoError(t, p.err)
	assert.Equal(t, "| `a\\|b` | c |\n", buf.String())
}

func TestDestinationListMarkdownDescribesDefaultVersion(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	err := RenderDestinationListMarkdown(&buf, DestinationList{
		Destinations: []DestinationSummary{
			{Type: "zendesk", DisplayName: "Zendesk", APIType: "ZENDESK", DefinitionVersions: []int64{1, 2}, DefaultVersion: 1, Verified: true, SourceTypes: []string{"web"}},
			{Type: "customerio_audience", DisplayName: "Customer.io Audience", APIType: "CUSTOMERIO_AUDIENCE", DefinitionVersions: []int64{1, 2}, DefaultVersion: 2, Verified: false,
				Enable: map[string]string{
					"RUDDERSTACK_CLI_EXPERIMENTAL":          "true",
					"RUDDERSTACK_X_UNVERIFIED_DESTINATIONS": "true",
				},
			},
		},
	})
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "| `zendesk` | Zendesk | ZENDESK | 1, 2 | 1 | yes | web |")
	assert.Contains(t, buf.String(), "| `customerio_audience` | Customer.io Audience | CUSTOMERIO_AUDIENCE | 1, 2 | 2 | no |")
	assert.Contains(t, buf.String(), "latest verified version, or the latest version if none is verified")
	assert.Contains(t, buf.String(), "Other versions may have a different status")
}

func TestRequiredCellReadsEveryRule(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "yes", requiredCell(Field{Required: true}))
	assert.Equal(t, "yes, once its parent is written", requiredCell(Field{RequiredWhenParentPresent: true}))
	assert.Equal(t,
		"if `a` is `true` and `b` is `x`; unless `c` is `y`; if `d` or `e` is set; not with `f`; "+
			"not if `h` is `false` and `i` is `z`; checked by `g_required`",
		requiredCell(Field{
			RequiredIf:     []Condition{{Key: "a", Value: true}, {Key: "b", Value: "x"}},
			RequiredUnless: []Condition{{Key: "c", Value: "y"}},
			RequiredWith:   []string{"d", "e"},
			ExcludedWith:   []string{"f"},
			ExcludedIf:     []Condition{{Key: "h", Value: false}, {Key: "i", Value: "z"}},
			CheckedBy:      []string{"g_required"},
		}),
	)
}

func TestAllowedCellReadsLimits(t *testing.T) {
	t.Parallel()

	two, eight := 2, 8
	assert.Equal(t, "pattern `short`, or a template; at least 2; at most 8",
		allowedCell(Field{Pattern: "short", AcceptsTemplate: true, Min: &two, Max: &eight}))
	assert.Equal(t, "`a`, `b`; no two items of the list may share a value",
		allowedCell(Field{Enum: []any{"a", "b"}, Unique: true}))
	assert.Equal(t, "`\"\"`, `a`, `b`",
		allowedCell(Field{Enum: []any{"", "a", "b"}}))
}

func TestSecretCellNamesTheVariableAndSlot(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "", secretCell(Field{}))
	assert.Equal(t, "yes", secretCell(Field{Secret: true}))
	assert.Equal(t, "yes, variable `SHOP_API_KEY`, slot `'{{ .SHOP_API_KEY }}'`",
		secretCell(Field{Secret: true, Var: "SHOP_API_KEY", Slot: "'{{ .SHOP_API_KEY }}'"}))
}
