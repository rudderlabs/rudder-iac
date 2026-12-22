package swift

import (
	"fmt"
	"strings"
	"unicode"
)

// tokenize splits a string into lowercased words at camelCase boundaries and
// at every character that is not a letter, digit, combining mark or "$".
//
// This is intentionally separate from core.SplitIntoWords for two reasons:
//  1. Acronym splitting: core.SplitIntoWords splits runs of uppercase letters
//     (e.g. "XMLParser" → ["XML", "Parser"]), which would change identifier
//     output for any plan names that include acronyms. Swift conventions also
//     capitalise only the first letter of acronyms in identifiers (XmlParser),
//     so the core behaviour would be semantically wrong here anyway.
//  2. Special-character handling: core does not strip special chars, so
//     tokenize turns them into word boundaries itself.
func tokenize(s string) []string {
	// Every other character is a word separator. Tokens go into identifiers,
	// so punctuation kept inside one would be written as code.
	s = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '$' {
			return r
		}
		return ' '
	}, s)

	// Insert space before uppercase letters that follow lowercase (camelCase split)
	var spaced strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) && unicode.IsLower(runes[i-1]) {
			spaced.WriteRune(' ')
		}
		spaced.WriteRune(r)
	}

	var tokens []string
	for _, word := range strings.Fields(spaced.String()) {
		// "$" stays inside a word, where Swift accepts it, but not at its edges.
		// A word must also start with a letter or digit: an identifier cannot
		// start with a combining mark, and a word of marks alone is no word.
		word = strings.TrimRight(word, "$")
		word = strings.TrimLeftFunc(word, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		})
		if word != "" {
			tokens = append(tokens, strings.ToLower(word))
		}
	}
	return tokens
}

// FormatTypeName converts prefix and name to PascalCase for use as a Swift type name.
// e.g. ("Track", "User Signed Up") → "TrackUserSignedUp"
// prefix may be empty when no prefix is needed.
func FormatTypeName(prefix, name string) string {
	combined := name
	if prefix != "" {
		combined = prefix + " " + name
	}
	tokens := tokenize(combined)
	var b strings.Builder
	for _, t := range tokens {
		r := []rune(t)
		if len(r) == 0 {
			continue
		}
		b.WriteRune(unicode.ToUpper(r[0]))
		b.WriteString(string(r[1:]))
	}
	typeName := b.String()
	if swiftReservedWords[typeName] {
		return "`" + typeName + "`"
	}
	return typeName
}

// FormatPropertyName converts a string to camelCase for Swift property/variable names.
// e.g. "device_type" → "deviceType"
func FormatPropertyName(s string) string {
	tokens := tokenize(s)
	if len(tokens) == 0 {
		return s
	}
	var b strings.Builder
	for i, t := range tokens {
		if len(t) == 0 {
			continue
		}
		r := []rune(t)
		if i == 0 {
			b.WriteString(string(r))
		} else {
			b.WriteRune(unicode.ToUpper(r[0]))
			b.WriteString(string(r[1:]))
		}
	}
	name := b.String()
	if swiftReservedWords[name] {
		return "`" + name + "`"
	}
	return name
}

// FormatMethodName converts prefix and name to camelCase for Swift method names.
// e.g. ("track", "User Signed Up") → "trackUserSignedUp"
// prefix may be empty when no prefix is needed.
func FormatMethodName(prefix, name string) string {
	combined := name
	if prefix != "" {
		combined = prefix + " " + name
	}
	return FormatPropertyName(combined)
}

// FormatEnumCaseName converts a value to a valid Swift enum case name.
// Numeric values get an "n" prefix. Reserved words get backtick escaping.
// Strings that tokenize to nothing (pure emoji/symbols) are encoded as Unicode codepoints.
// e.g. "GET" → "get", 200 → "n200", "1.5" → "n15", "🎯" → "u1F3AF"
func FormatEnumCaseName(s string) string {
	name := FormatPropertyName(s)

	// If tokenize yielded nothing (pure emoji/symbols), FormatPropertyName returns
	// s unchanged and the result is not a valid identifier. Encode as codepoints.
	if len(tokenize(s)) == 0 {
		name = unicodeEscape(s)
	}

	if r := []rune(name); len(r) > 0 && unicode.IsDigit(r[0]) {
		name = "n" + name
	}
	return name
}

// unicodeEscape encodes s as "u" followed by the hex codepoints of its runes.
// Used as a fallback for strings that produce no valid identifier tokens.
func unicodeEscape(s string) string {
	var b strings.Builder
	b.WriteRune('u')
	for _, r := range s {
		fmt.Fprintf(&b, "%X", r)
	}
	return b.String()
}
