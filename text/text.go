// Package text holds small string helpers for the demo project.
package text

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Title upper-cases the first letter of each word in s.
func Title(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		if w == "" {
			continue
		}
		r, size := utf8.DecodeRuneInString(w)
		words[i] = string(unicode.ToUpper(r)) + w[size:]
	}
	return strings.Join(words, " ")
}

// Slug turns s into lowercase words joined by hyphens. Words are separated by
// unicode.IsSpace; within a word only letters and digits are kept and
// lowercased, and words left empty are skipped.
func Slug(s string) string {
	var parts []string
	for _, w := range strings.Fields(s) {
		var b strings.Builder
		for _, r := range w {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(unicode.ToLower(r))
			}
		}
		if b.Len() > 0 {
			parts = append(parts, b.String())
		}
	}
	return strings.Join(parts, "-")
}
