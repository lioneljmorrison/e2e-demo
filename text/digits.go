package text

// CountDigits returns the number of digit characters in s, judged one byte at
// a time. It counts only the ten exact ASCII digit runes: 0, 1, 2, 3, 4, 5, 6,
// 7, 8 and 9. Every other rune is ignored: letters, punctuation, whitespace,
// signs and separators, decimal digits from other scripts (including Arabic-
// Indic, Devanagari and fullwidth forms), superscripts, fractions, circled and
// Roman numerals, combining marks, or invalid UTF-8 bytes, which never cause a
// panic; a plain digit beside them still counts. Thus a digit counts wherever
// it stands, including at the very start or end of the string, an empty string
// returns 0.
func CountDigits(s string) int {
	count := 0
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= '0' && c <= '9' {
			count++
		}
	}
	return count
}
