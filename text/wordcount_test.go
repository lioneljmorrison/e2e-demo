package text

import (
	"fmt"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

type wordCountCase struct {
	name, in string
	want     int
}

func checkWordCount(t *testing.T, cases []wordCountCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := WordCount(tc.in); got != tc.want {
				t.Errorf("WordCount(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestWordCountBasic(t *testing.T) {
	checkWordCount(t, []wordCountCase{
		{"one word", "hello", 1},
		{"two words", "hello world", 2},
		{"many words", "the quick brown fox jumps", 5},
		{"single character words", "a b c", 3},
		{"repeated same word", "ha ha ha", 3},
		{"mixed case", "HeLLo WoRLD", 2},
		{"digits as words", "Route 66 at 3D", 4},
		{"non-ASCII letters", "\u00e9cole \u00fcber \u00f1and\u00fa", 3},
		{"letters without case", "\u6771\u4eac 2024", 2},
		{"combining mark stays in its word", "cafe\u0301 noir", 2},
		{"Cyrillic with punctuation", "ПРИВЕТ, Мир!", 2},
	})
}

func TestWordCountEmptyAndWhitespaceOnly(t *testing.T) {
	checkWordCount(t, []wordCountCase{
		{"empty", "", 0},
		{"one space", " ", 0},
		{"several spaces", "   ", 0},
		{"ASCII whitespace only", "\t\n\v\f\r", 0},
		{"non-ASCII whitespace only", "\u00a0\u3000\u2003\u2028\u2029\u0085", 0},
		{"only punctuation is one word", "!?.,-&", 1},
		{"symbols standing alone", "! ? . , - &", 6},
		{"zero-width space is not whitespace", "\u200b", 1},
		{"BOM is not whitespace", "\ufeff", 1},
		{"replacement character is not whitespace", "\ufffd", 1},
		{"zero byte is not whitespace", "\x00", 1},
		{"zero bytes separated by spaces", "\x00 \x00", 2},
	})
}

func TestWordCountWhitespace(t *testing.T) {
	checkWordCount(t, []wordCountCase{
		{"repeated spaces", "hello    wide  world", 3},
		{"leading and trailing spaces", "  hello world  ", 2},
		{"tabs and newlines", "\thello\n\nwide\r\nworld\n", 3},
		{"vertical tab and form feed", "a\vb\fc", 3},
		{"no-break space", "hello\u00a0world", 2},
		{"ideographic space", "hello\u3000world", 2},
		{"em and en spaces", "a\u2003b\u2002c", 3},
		{"line and paragraph separators", "a\u2028b\u2029c", 3},
		{"next line", "a\u0085b", 2},
		{"narrow no-break space", "a\u202fb", 2},
		{"zero-width space does not split", "a\u200bb c", 2},
		{"zero-width joiner does not split", "A\U0001F469\u200d\U0001F4BBB", 1},
		{"word joiner does not split", "a\u2060b", 1},
		{"BOM does not split", "\ufeffabc", 1},
	})
}

func TestWordCountPunctuation(t *testing.T) {
	checkWordCount(t, []wordCountCase{
		{"comma and exclamation mark", "Hello, World!", 2},
		{"apostrophe stays inside a word", "don't stop", 2},
		{"hyphen stays inside a word", "well-known fact", 2},
		{"comma without a space", "a,b c", 2},
		{"underscore", "snake_case name", 2},
		{"symbol standing alone", "rock & roll", 3},
		{"several symbols standing alone", "a - & - b", 5},
		{"symbols at both ends", "-- hello world ??", 4},
		{"symbols attached at both ends", "-hello world-", 2},
		{"emoji standing alone", "go \U0001F680 fast", 3},
		{"emoji inside a word", "go\U0001F680fast", 1},
		{"URL and email address", "see https://example.com/a?b=1 or a@b.com", 4},
	})
}

func TestWordCountInvalidUTF8(t *testing.T) {
	checkWordCount(t, []wordCountCase{
		{"single invalid byte", "\xff", 1},
		{"two invalid bytes", "\xff\xfe", 1},
		{"invalid bytes separated by a space", "\xff \xfe", 2},
		{"invalid byte inside a word", "a\xffb c", 2},
		{"cut-off rune before a space", "caf\xc3 noir", 2},
		{"invalid byte beside a non-ASCII letter", "\u00e9\xff b", 2},
		{"replacement character in the input", "a\ufffdb c", 2},
	})
}

// TestWordCountEveryASCIICharacter puts each ASCII character inside a word,
// between words and standing alone, so no separator or ordinary character is
// missed.
func TestWordCountEveryASCIICharacter(t *testing.T) {
	const spaces = " \t\n\v\f\r"

	for c := 0; c < 128; c++ {
		ch := string(rune(c))
		isSpace := strings.ContainsRune(spaces, rune(c))
		t.Run(fmt.Sprintf("0x%02x", c), func(t *testing.T) {
			inside := "x" + ch + "y"
			wantInside := 1
			if isSpace {
				wantInside = 2
			}
			if got := WordCount(inside); got != wantInside {
				t.Errorf("WordCount(%q) = %d, want %d", inside, got, wantInside)
			}
			alone := "x " + ch + " y"
			wantAlone := 2
			if !isSpace {
				wantAlone = 3
			}
			if got := WordCount(alone); got != wantAlone {
				t.Errorf("WordCount(%q) = %d, want %d", alone, got, wantAlone)
			}
		})
	}
}

// TestWordCountEveryRune checks every valid rune between two letters, so the
// separator set is exactly unicode.IsSpace.
func TestWordCountEveryRune(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !utf8.ValidRune(r) {
			continue
		}
		in := "a" + string(r) + "b"
		want := 1
		if unicode.IsSpace(r) {
			want = 2
		}
		if got := WordCount(in); got != want {
			t.Fatalf("WordCount(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestWordCountLongText(t *testing.T) {
	checkWordCount(t, []wordCountCase{
		{"many repeated words", strings.Repeat("one two three ", 1000), 3000},
		{"one very long word", strings.Repeat("a", 5000), 1},
		{"only whitespace", strings.Repeat(" ", 5000), 0},
		{"non-ASCII separators", strings.Repeat("x\u00a0", 500), 500},
	})
}

// TestExistingHelpersUnchangedBesideWordCount checks that adding WordCount does
// not change the results of Title, Slug or Reverse.
func TestExistingHelpersUnchangedBesideWordCount(t *testing.T) {
	cases := []struct {
		count int

		name, in, title, slug, reverse string
	}{
		{0, "empty", "", "", "", ""},
		{2, "ASCII punctuation", "hello, World!", "Hello, World!", "hello-world", "!dlroW ,olleh"},
		{2, "extra spaces", " a  b ", "A B", "a-b", " b  a "},
		{3, "symbols", "  rock &  rOLL ", "Rock & ROLL", "rock-roll", " LLOr  & kcor  "},
		{2, "accented", "\u00e9t\u00e9 n\u00e9", "\u00c9t\u00e9 N\u00e9", "\u00e9t\u00e9-n\u00e9", "\u00e9n \u00e9t\u00e9"},
		{3, "non-ASCII spaces", "\u00a0\u00e9cole\u3000\u00fcber\u00a0hello", "\u00c9cole \u00dcber Hello", "\u00e9cole-\u00fcber-hello", "olleh\u00a0reb\u00fc\u3000eloc\u00e9\u00a0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := WordCount(tc.in); got != tc.count {
				t.Errorf("WordCount(%q) = %d, want %d", tc.in, got, tc.count)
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
		})
	}
}
