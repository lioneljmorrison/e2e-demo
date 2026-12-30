package text

// CountVowels returns the number of vowels in s, judged one rune at a time
// without normalization. It counts only the ten exact ASCII vowel runes:
// a, e, i, o, u and their uppercase forms A, E, I, O, U. Every other rune is
// ignored: y and Y are not vowels, and neither are accented or other non-ASCII
// letters (including U+0130, whose simple lowercase mapping is a plain i),
// combining marks, or invalid UTF-8 bytes, which never cause a panic; a plain
// vowel beside them still counts. Thus a plain vowel followed by a separate
// combining mark counts that vowel once, the mark adds nothing, and an empty
// string returns 0.
func CountVowels(s string) int {
	count := 0
	for _, r := range s {
		switch r {
		case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
			count++
		}
	}
	return count
}
