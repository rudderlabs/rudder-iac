package typescript

import (
	"strings"
	"unicode"
)

// tokenize splits a string into words by spaces, underscores, hyphens, dots,
// dollar signs, and camelCase boundaries. Non-letter/digit characters are
// stripped from word edges (but not from the middle of a token), and all
// tokens are lowercased.
//
// Mirrors Swift's tokenize: kept separate from core.SplitIntoWords so acronym
// runs (e.g. "XMLParser") collapse to a single token rather than splitting,
// which keeps generated identifiers stable for plans that contain acronyms.
//
// `$` is included as a separator (in addition to edge-trimming) because
// developer-supplied event names like "$Variable$String" should split into
// distinct words rather than collapse "Variable$String" into a single token.
func tokenize(s string) []string {
	s = strings.NewReplacer("_", " ", "-", " ", ".", " ", "$", " ").Replace(s)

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
		word = strings.TrimFunc(word, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		})
		if word != "" {
			tokens = append(tokens, strings.ToLower(word))
		}
	}
	return tokens
}

// identifierWords turns every character that cannot be part of a word into a
// space. Type and method names are written as bare identifiers, with no quoted
// form to fall back on, so punctuation kept inside a token would be written as
// code. Property names keep the plain tokenize: an invalid one is emitted as a
// quoted key.
func identifierWords(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) {
			return r
		}
		return ' '
	}, s)
}

// FormatTypeName converts prefix and name to PascalCase for use as a TypeScript
// type/interface/class name. e.g. ("Identify", "Traits") → "IdentifyTraits".
// prefix may be empty.
//
// PascalCase identifiers are not escaped: TS reserved words are all-lowercase
// keywords, so PascalCase output cannot collide with them.
func FormatTypeName(prefix, name string) string {
	combined := name
	if prefix != "" {
		combined = prefix + " " + name
	}
	tokens := tokenize(identifierWords(combined))
	var b strings.Builder
	for _, t := range tokens {
		r := []rune(t)
		if len(r) == 0 {
			continue
		}
		b.WriteRune(unicode.ToUpper(r[0]))
		b.WriteString(string(r[1:]))
	}
	return b.String()
}

// FormatPropertyName converts a string to camelCase for TypeScript
// property/variable names. e.g. "device_type" → "deviceType". When the result
// would be a reserved word, an underscore suffix is appended ("class" →
// "class_") to avoid collision with TS keywords or built-in types.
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
	if tsReservedWords[name] {
		return name + "_"
	}
	return name
}

// FormatMethodName converts prefix and name to camelCase for TypeScript method
// names. e.g. ("track", "User Signed Up") → "trackUserSignedUp". prefix may be
// empty.
func FormatMethodName(prefix, name string) string {
	combined := name
	if prefix != "" {
		combined = prefix + " " + name
	}
	return FormatPropertyName(identifierWords(combined))
}
