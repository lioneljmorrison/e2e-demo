package text

import (
	"strings"
	"testing"
)

func TestStatsOfMatchesHelpers(t *testing.T) {
	cases := []struct {
		name, in string
		want     Stats
	}{
		{"ordinary phrase", "a blue kite", Stats{Words: 3, Vowels: 5}},
		{"digit-only word", "hello world 123", Stats{Words: 3, Vowels: 3, Digits: 3}},
		{"digits joined to letters", "0A a009 b2", Stats{Words: 3, Vowels: 2, Digits: 5}},
		{"punctuation and a signed decimal", "!? -12.34 z", Stats{Words: 3, Digits: 4}},
		{"Unicode whitespace and lookalikes", "\u00a0I\u0301\u2003\u0130\u00e9\u3000Y\u0663\uff19 4", Stats{Words: 4, Vowels: 1, Digits: 1}},
		{"zero-width space inside a token", "e\u200bO5", Stats{Words: 1, Vowels: 2, Digits: 1}},
		{"only invalid bytes and a space", "\xff \xfe", Stats{Words: 2}},
		{"invalid bytes beside a digit and vowel", "\xff 7\xc3A\x80", Stats{Words: 2, Vowels: 1, Digits: 1}},
		{"repeated groups", strings.Repeat(" A9 EE\t", 64), Stats{Words: 128, Vowels: 192, Digits: 64}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := StatsOf(tc.in)
			fromHelpers := Stats{
				Words:  WordCount(tc.in),
				Vowels: CountVowels(tc.in),
				Digits: CountDigits(tc.in),
			}
			if fromHelpers != tc.want {
				t.Errorf("existing helper counts for %q = %#v, want %#v", tc.in, fromHelpers, tc.want)
			}
			if got != fromHelpers {
				t.Errorf("StatsOf(%q) = %#v, want existing helper counts %#v", tc.in, got, fromHelpers)
			}
		})
	}
}

func TestStatsOfEmptyAndWhitespace(t *testing.T) {
	cases := []struct {
		name, in string
	}{
		{"empty", ""},
		{"ASCII whitespace", " \t\n\r"},
		{"Unicode whitespace", "\u00a0\u2003\u3000"},
	}
	const wantString = "0 words, 0 vowels, 0 digits"
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := StatsOf(tc.in)
			if got != (Stats{}) {
				t.Errorf("StatsOf(%q) = %#v, want zero counts", tc.in, got)
			}
			if formatted := got.String(); formatted != wantString {
				t.Errorf("StatsOf(%q).String() = %q, want %q", tc.in, formatted, wantString)
			}
		})
	}
}

func TestStatsOfString(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"plural counts", "a blue kite27", "3 words, 5 vowels, 2 digits"},
		{"singular counts", "a1", "1 word, 1 vowel, 1 digit"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := StatsOf(tc.in).String(); got != tc.want {
				t.Errorf("StatsOf(%q).String() = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestStatsString(t *testing.T) {
	cases := []struct {
		name string
		in   Stats
		want string
	}{
		{"zero value", Stats{}, "0 words, 0 vowels, 0 digits"},
		{"only word is singular", Stats{Words: 1, Vowels: 5, Digits: 2}, "1 word, 5 vowels, 2 digits"},
		{"only vowel is singular", Stats{Words: 4, Vowels: 1}, "4 words, 1 vowel, 0 digits"},
		{"only digit is singular", Stats{Vowels: 3, Digits: 1}, "0 words, 3 vowels, 1 digit"},
		{"vowel and digit are singular", Stats{Words: 2, Vowels: 1, Digits: 1}, "2 words, 1 vowel, 1 digit"},
		{"all singular", Stats{Words: 1, Vowels: 1, Digits: 1}, "1 word, 1 vowel, 1 digit"},
		{"multi-digit counts", Stats{Words: 12, Vowels: 30, Digits: 104}, "12 words, 30 vowels, 104 digits"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.in.String(); got != tc.want {
				t.Errorf("(%#v).String() = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
