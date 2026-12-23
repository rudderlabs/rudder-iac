package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormattedMap_PrintsListEntriesOnePerLine(t *testing.T) {
	out := FormattedMap(map[string]any{"mappings": []any{map[string]any{"from": "email", "to": "Email"}}})

	assert.Contains(t, out, "- from: email, to: Email\n")
}
