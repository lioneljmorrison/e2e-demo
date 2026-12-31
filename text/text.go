// Package text holds small string helpers for the demo project.
package text

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Title upper-cases the first rune of each whitespace-delimited word in s. A
// word that begins with punctuation or a digit is therefore unchanged:
// "(hello)" and "3rd" stay as they are. White space is kept as it was: spaces,
// tabs, line breaks and other unicode.IsSpace characters are copied unchanged,
// wherever they are in the text.
func Title(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	wordStart := true
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch {
		case unicode.IsSpace(r):
			b.WriteString(s[i : i+size])
			wordStart = true
		case wordStart:
			if r == utf8.RuneError {
				b.WriteString("\uFFFD")
			} else {
				b.WriteRune(unicode.ToUpper(r))
			}
			wordStart = false
		default:
			b.WriteString(s[i : i+size])
		}
		i += size
	}
	return b.String()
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

// WordCount returns the number of whitespace-delimited words in s. Words are
// maximal runs of non-whitespace characters, separated by unicode.IsSpace;
// consecutive whitespace counts as one separator and leading or trailing
// whitespace is ignored, so an empty or whitespace-only s has 0 words.
func WordCount(s string) int {
	return len(strings.Fields(s))
}

// Truncate shortens s to at most n runes, counting runes and not bytes, as in
// Reverse; invalid bytes each count as one rune, as in
// utf8.RuneCountInString. When s has more than n runes, the result is the
// first n-1 runes of s followed by a single ellipsis character (U+2026), which
// counts towards the limit, so the result has exactly n runes. n of 0 or less
// returns the empty string.
func Truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	if n == 1 {
		return "\u2026"
	}
	cut := 0
	for count := 0; count < n-1; count++ {
		_, size := utf8.DecodeRuneInString(s[cut:])
		cut += size
	}
	return s[:cut] + "\u2026"
}

// Reverse returns s with its runes in the opposite order. It works on single
// runes, not on bytes or on displayed characters: combining marks, joined
// emoji, flags and similar groups get no special handling, and their runes are
// reversed one by one. White space and case are kept: nothing is trimmed,
// collapsed or changed in case. Title also keeps white space, but upper-cases
// the start of each word. Slug keeps neither: it drops white space at the
// ends, puts one hyphen between words and lower-cases letters.
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
