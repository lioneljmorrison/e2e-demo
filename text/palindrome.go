package text

import "unicode"

// Palindrome reports whether s reads the same forwards and backwards once
// case, spaces, punctuation and everything that is not a letter or a decimal
// digit are ignored. Comparison is on runes, not bytes: multi-byte letters
// are compared as letters, and case is normalized per rune with
// unicode.ToLower, not full Unicode case folding. An empty string, or one
// with no letters or digits, returns true. Invalid UTF-8 bytes decode as
// U+FFFD during rune iteration and are ignored like any other character.
func Palindrome(s string) bool {
	var kept []rune
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			kept = append(kept, unicode.ToLower(r))
		}
	}
	for i, j := 0, len(kept)-1; i < j; i, j = i+1, j-1 {
		if kept[i] != kept[j] {
			return false
		}
	}
	return true
}
