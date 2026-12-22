package swift

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/rudderlabs/rudder-iac/typer/generator/core"
)

// EscapeSwiftStringLiteral escapes a string for use inside Swift string literals.
func EscapeSwiftStringLiteral(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, "\r", `\r`)
	s = strings.ReplaceAll(s, "\t", `\t`)
	return s
}

// EscapeSwiftComment escapes content for /// doc comments (single-line style).
// The Swift lexer ends a line at a line feed or a carriage return, and at no
// other character (U+2028 and U+2029 included), so both become spaces.
func EscapeSwiftComment(s string) string {
	return strings.NewReplacer("\n", " ", "\r", " ").Replace(s)
}

// FormatSwiftLiteral formats a Go value as a Swift literal.
func FormatSwiftLiteral(value any) string {
	if value == nil {
		return "nil"
	}
	switch v := value.(type) {
	case string:
		return fmt.Sprintf(`"%s"`, EscapeSwiftStringLiteral(v))
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", v)
	case float32, float64:
		return fmt.Sprintf("%g", v)
	case bool:
		return fmt.Sprintf("%t", v)
	case json.Number:
		if core.IsJSONNumber(string(v)) {
			return string(v)
		}
	}
	// Enum and match values arrive as []any from plan files, so a list or a map
	// can get here. Quoting its text keeps it from being written as code.
	return FormatSwiftLiteral(fmt.Sprintf("%v", value))
}
