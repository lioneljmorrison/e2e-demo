package text

import (
	"fmt"
	"strings"
	"testing"
)

type slugCase struct {
	name, in, want string
}

func checkSlug(t *testing.T, cases []slugCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Slug(tc.in); got != tc.want {
				t.Errorf("Slug(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestSlugSpaces(t *testing.T) {
	checkSlug(t, []slugCase{
		{"one word", "hello", "hello"},
		{"two words", "hello world", "hello-world"},
		{"many words", "the quick brown fox jumps", "the-quick-brown-fox-jumps"},
		{"repeated spaces", "hello    wide  world", "hello-wide-world"},
		{"leading and trailing spaces", "  hello world  ", "hello-world"},
		{"tabs and newlines", "\thello\n\nwide\r\nworld\n", "hello-wide-world"},
		{"no-break space", "hello\u00a0world", "hello-world"},
		{"ideographic space", "hello\u3000world", "hello-world"},
	})
}

func TestSlugPunctuation(t *testing.T) {
	checkSlug(t, []slugCase{
		{"comma and exclamation mark", "Hello, World!", "hello-world"},
		{"apostrophe", "don't stop", "dont-stop"},
		{"comma without a space", "a,b c", "ab-c"},
		{"hyphen inside a word", "well-known fact", "wellknown-fact"},
		{"repeated hyphens inside a word", "a--b", "ab"},
		{"underscore", "snake_case name", "snakecase-name"},
		{"symbol standing alone", "rock & roll", "rock-roll"},
		{"several symbols standing alone", "a - & - b", "a-b"},
		{"symbols standing alone at both ends", "-- hello world ??", "hello-world"},
		{"symbols attached at both ends", "-hello world-", "hello-world"},
		{"emoji standing alone", "go \U0001F680 fast", "go-fast"},
		{"emoji inside a word", "go\U0001F680fast", "gofast"},
	})
}

func TestSlugUppercase(t *testing.T) {
	checkSlug(t, []slugCase{
		{"single letter", "A", "a"},
		{"all capitals", "HELLO WORLD", "hello-world"},
		{"mixed case is one word", "HTTPServer camelCase", "httpserver-camelcase"},
		{"accented capitals", "\u00c9COLE \u00d1AND\u00da", "\u00e9cole-\u00f1and\u00fa"},
		{"Cyrillic capitals", "ПРИВЕТ, Мир!", "привет-мир"},
	})
}

func TestSlugDigits(t *testing.T) {
	checkSlug(t, []slugCase{
		{"only digits", "0123456789", "0123456789"},
		{"digits as a word", "Route 66", "route-66"},
		{"digits beside letters", "2nd Place, 3D", "2nd-place-3d"},
		{"separators inside a number", "$1,000.50 + tax", "100050-tax"},
		{"digits outside ASCII", "room \u0663\u0664", "room-\u0663\u0664"},
		{"numbers that are not digits", "x\u00b2 \u00bd y", "x-y"},
	})
}

func TestSlugNothingToKeep(t *testing.T) {
	checkSlug(t, []slugCase{
		{"empty", "", ""},
		{"one space", " ", ""},
		{"mixed whitespace", " \t\r\n ", ""},
		{"one hyphen", "-", ""},
		{"only punctuation", "!?.,", ""},
		{"punctuation and spaces", " ! - ? ", ""},
	})
}

func TestSlugUnicodeAndInvalidInput(t *testing.T) {
	checkSlug(t, []slugCase{
		{"accented letter is kept", "caf\u00e9 au lait", "caf\u00e9-au-lait"},
		{"letters without case", "東京 2024", "東京-2024"},
		{"combining mark is dropped", "cafe\u0301 noir", "cafe-noir"},
		{"zero-width space does not split", "a\u200bb c", "ab-c"},
		{"invalid byte inside a word", "a\xffb c", "ab-c"},
		{"cut-off rune before a space", "caf\xc3 noir", "caf-noir"},
		{"only invalid bytes", "\xff \xfe", ""},
	})
}

// TestSlugEveryASCIICharacter puts each ASCII character inside a word, so no
// letter, digit, space, symbol or control character is missed.
func TestSlugEveryASCIICharacter(t *testing.T) {
	const upper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const lower = "abcdefghijklmnopqrstuvwxyz"
	const digits = "0123456789"
	const spaces = " \t\n\v\f\r"

	for c := 0; c < 128; c++ {
		ch := string(rune(c))
		want := "xy"
		if i := strings.Index(upper, ch); i >= 0 {
			want = "x" + lower[i:i+1] + "y"
		} else if strings.Contains(lower+digits, ch) {
			want = "x" + ch + "y"
		} else if strings.Contains(spaces, ch) {
			want = "x-y"
		}
		t.Run(fmt.Sprintf("0x%02x", c), func(t *testing.T) {
			in := "x" + ch + "y"
			if got := Slug(in); got != want {
				t.Errorf("Slug(%q) = %q, want %q", in, got, want)
			}
		})
	}
}

// TestTitleUnchangedBesideSlug checks that Title keeps the case and
// punctuation that Slug removes.
func TestTitleUnchangedBesideSlug(t *testing.T) {
	cases := []struct {
		in, title, slug string
	}{
		{"", "", ""},
		{"hello, wide-world!", "Hello, Wide-world!", "hello-wideworld"},
		{"  rock &  rOLL ", "Rock & ROLL", "rock-roll"},
	}
	for _, tc := range cases {
		if got := Title(tc.in); got != tc.title {
			t.Errorf("Title(%q) = %q, want %q", tc.in, got, tc.title)
		}
		if got := Slug(tc.in); got != tc.slug {
			t.Errorf("Slug(%q) = %q, want %q", tc.in, got, tc.slug)
		}
	}
}
