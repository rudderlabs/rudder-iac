package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormattedMap_PrintsListEntriesOnePerLine(t *testing.T) {
	out := FormattedMap(map[string]any{"mappings": []any{map[string]any{"from": "email", "to": "Email"}}})

	assert.Contains(t, out, "- from: email, to: Email\n")
}

func TestFormattedMap_StripsControlCharactersButKeepsLineBreaks(t *testing.T) {
	out := FormattedMap(map[string]any{
		"name":  "Users\u001b[2J",
		"sql":   "SELECT id\n\tFROM users",
		"items": []any{map[string]any{"a\u0007": "b\u001b]0;x\u0007"}},
	})

	assert.NotContains(t, out, "\u001b[2J")
	assert.NotContains(t, out, "\u001b]")
	assert.NotContains(t, out, "\u0007")
	assert.Contains(t, out, "Users[2J")
	assert.Contains(t, out, "SELECT id\n\tFROM users")
}

func TestFormattedMap_KeepsCarriageReturnLinesApartAndKeysOnOneLine(t *testing.T) {
	out := FormattedMap(map[string]any{
		"sql":     "SELECT 1 -- note\rFROM users",
		"options": map[string]any{"host\npassword": "x"},
	})

	assert.Contains(t, out, "-- note\nFROM users")
	assert.Contains(t, out, "hostpassword")
}
