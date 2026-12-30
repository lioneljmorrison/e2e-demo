package text

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

type vowelCase struct {
	name string
	in   string
	want int
}

func checkVowels(t *testing.T, cases []vowelCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CountVowels(tc.in); got != tc.want {
				t.Errorf("CountVowels(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestCountVowelsBasic(t *testing.T) {
	checkVowels(t, []vowelCase{
		{"empty", "", 0},
		{"one lowercase vowel", "a", 1},
		{"every lowercase vowel", "aeiou", 5},
		{"one lowercase word", "banana", 3},
		{"all lowercase vowels in a word", "education", 5},
		{"repeated vowels in a word", "queue", 4},
		{"many vowels in a word", "onomatopoeia", 8},
		{"repeated word", "ha ha ha", 3},
	})
}

func TestCountVowelsUpperCase(t *testing.T) {
	checkVowels(t, []vowelCase{
		{"single A", "A", 1},
		{"single E", "E", 1},
		{"single I", "I", 1},
		{"single O", "O", 1},
		{"single U", "U", 1},
		{"every uppercase vowel", "AEIOU", 5},
		{"alternating case", "AeIoU", 5},
		{"alternating case again", "aEiOu", 5},
		{"both cases of every vowel", "aAeEiIoOuU", 10},
		{"mixed-case word", "EdUcAtIoN", 5},
		{"mixed-case phrase", "The QUICK brown FOX", 5},
	})
}

func TestCountVowelsNoVowels(t *testing.T) {
	checkVowels(t, []vowelCase{
		{"consonants", "BCDFGHJKLMNPQRSTVWXZ", 0},
		{"digits", "1234567890", 0},
		{"punctuation and symbols", "!?.,-_&*()[]{}", 0},
		{"whitespace", " \t\n\r\v\f", 0},
		{"zero byte", "\x00", 0},
		{"replacement character", "\ufffd", 0},
		{"single emoji", "\U0001F680", 0},
		{"consonant word", "rhythm", 0},
	})
}

func TestCountVowelsYIsNotAVowel(t *testing.T) {
	checkVowels(t, []vowelCase{
		{"lowercase y", "y", 0},
		{"uppercase Y", "Y", 0},
		{"word of y and consonants", "rhythm", 0},
		{"y beside plain vowels", "yes", 1},
		{"uppercase y beside plain vowels", "YELLOW", 2},
		{"two plain vowels and y", "yay", 1},
		{"uppercase two plain vowels and y", "YAY", 1},
		{"all vowels and y in both cases", "AEIOUYaeiouy", 10},
	})
}

func TestCountVowelsAccentedAndCombining(t *testing.T) {
	checkVowels(t, []vowelCase{
		{"precomposed acute e", "\u00e9", 0},
		{"precomposed uppercase acute E", "\u00c9", 0},
		{"precomposed accented a", "\u00e0\u00e1\u00e2\u00e3\u00e4\u00e5", 0},
		{"precomposed accented word", "caf\u00e9", 1},
		{"precomposed accented-only phrase", "\u00e9t\u00e9 n\u00e9", 0},
		{"capital dotted I", "\u0130", 0},
		{"capital dotted I beside plain I", "\u0130I", 1},
		{"decomposed e with acute", "e\u0301", 1},
		{"decomposed word", "cafe\u0301", 2},
		{"two combining marks after a vowel", "a\u0301\u0308", 1},
		{"combining mark alone", "\u0301", 0},
		{"combining mark after a consonant", "b\u0301", 0},
		{"combining mark before a vowel", "\u0301a", 1},
		{"accented letters beside plain vowels", "caf\u00e9 au lait", 5},
	})
}

func TestCountVowelsNonASCII(t *testing.T) {
	checkVowels(t, []vowelCase{
		{"Cyrillic", "\u043f\u0440\u0438\u0432\u0435\u0442", 0},
		{"Greek", "\u03b1\u03b5\u03b7\u03b9\u03bf\u03c5\u03c9", 0},
		{"Hiragana vowels", "\u3042\u3044\u3046\u3048\u304a", 0},
		{"fullwidth lowercase vowels", "\uff41\uff45\uff49\uff4f\uff55", 0},
		{"fullwidth uppercase vowels", "\uff21\uff25\uff29\uff2f\uff35", 0},
		{"mathematical bold a", "\U0001D41A", 0},
		{"non-ASCII letters beside plain vowels", "\u00e9a\u6771o", 2},
		{"emoji and replacement character beside plain vowels", "\U0001F680a\ufffde", 2},
	})
}

func TestCountVowelsInvalidUTF8(t *testing.T) {
	checkVowels(t, []vowelCase{
		{"lone invalid byte", "\xff", 0},
		{"two invalid bytes", "\xff\xfe", 0},
		{"invalid bytes around lowercase vowel", "\xffa\xfe", 1},
		{"invalid bytes around uppercase vowel", "\xffA\xfe", 1},
		{"invalid byte between two vowels", "e\x80U", 2},
		{"cut-off rune at the end", "caf\xc3", 1},
		{"cut-off rune before a vowel", "\xc3a", 1},
		{"valid accented letter then invalid byte", "\xc3\xa9\xff", 0},
		{"replacement character between vowels", "a\ufffde", 2},
		{"zero byte between vowels", "a\x00e", 2},
		{"invalid byte beside accented letter and vowel", "\xff\u00e9a", 1},
	})
}

func TestCountVowelsEveryASCIICharacter(t *testing.T) {
	for c := 0; c < 128; c++ {
		ch := string(rune(c))
		want := 0
		switch c {
		case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
			want = 1
		}
		if got := CountVowels(ch); got != want {
			t.Errorf("CountVowels(%q) = %d, want %d", ch, got, want)
		}
		if got := CountVowels("a" + ch + "b"); got != want+1 {
			t.Errorf("CountVowels(%q) = %d, want %d", "a"+ch+"b", got, want+1)
		}
	}
}

func TestCountVowelsEveryRune(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !utf8.ValidRune(r) {
			continue
		}
		want := 1
		switch r {
		case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
			want = 2
		}
		in := "a" + string(r) + "b"
		if got := CountVowels(in); got != want {
			t.Fatalf("CountVowels(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestCountVowelsLongText(t *testing.T) {
	const groups = 5000
	checkVowels(t, []vowelCase{
		{"mixed groups", strings.Repeat("aE\u00e9y\u0301 ", groups), 2 * groups},
		{"only vowels", strings.Repeat("aeiouAEIOU", 1000), 10000},
		{"no vowels", strings.Repeat("bcdy\u00e9 ", 1000), 0},
	})
}

func TestExistingHelpersUnchangedBesideCountVowels(t *testing.T) {
	cases := []struct {
		name, in             string
		vowels               int
		title, slug, reverse string
		words                int
	}{
		{"empty", "", 0, "", "", "", 0},
		{"ASCII", "hello, World!", 3, "Hello, World!", "hello-world", "!dlroW ,olleh", 2},
		{"extra spaces", " a  b ", 1, "A B", "a-b", " b  a ", 2},
		{"accented", "\u00e9t\u00e9 n\u00e9", 0, "\u00c9t\u00e9 N\u00e9", "\u00e9t\u00e9-n\u00e9", "\u00e9n \u00e9t\u00e9", 2},
		{"mixed case", "AeIoU y", 5, "AeIoU Y", "aeiou-y", "y UoIeA", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CountVowels(tc.in); got != tc.vowels {
				t.Errorf("CountVowels(%q) = %d, want %d", tc.in, got, tc.vowels)
			}
			if got := Title(tc.in); got != tc.title {
				t.Errorf("Title(%q) = %q, want %q", tc.in, got, tc.title)
			}
			if got := Slug(tc.in); got != tc.slug {
				t.Errorf("Slug(%q) = %q, want %q", tc.in, got, tc.slug)
			}
			if got := Reverse(tc.in); got != tc.reverse {
				t.Errorf("Reverse(%q) = %q, want %q", tc.in, got, tc.reverse)
			}
			if got := WordCount(tc.in); got != tc.words {
				t.Errorf("WordCount(%q) = %d, want %d", tc.in, got, tc.words)
			}
		})
	}
}
