package text

import "strconv"

// Stats holds the combined word, vowel and digit counts of a string.
type Stats struct {
	Words, Vowels, Digits int
}

// StatsOf returns the word, vowel and digit counts of s, computed with the
// same rules as WordCount, CountVowels and CountDigits.
func StatsOf(s string) Stats {
	return Stats{
		Words:  WordCount(s),
		Vowels: CountVowels(s),
		Digits: CountDigits(s),
	}
}

// String formats the counts for display, choosing the singular or plural
// label independently for each count. For example, StatsOf("a blue kite27")
// formats as "3 words, 5 vowels, 2 digits".
func (s Stats) String() string {
	return formatCount(s.Words, "word") + ", " +
		formatCount(s.Vowels, "vowel") + ", " +
		formatCount(s.Digits, "digit")
}

// formatCount writes n followed by its singular or plural label.
func formatCount(n int, label string) string {
	if n == 1 {
		return "1 " + label
	}
	return strconv.Itoa(n) + " " + label + "s"
}
