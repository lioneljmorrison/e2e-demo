package text

import (
	"math"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

type truncateCase struct {
	name string
	in   string
	n    int
	want string
}

func checkTruncate(t *testing.T, cases []truncateCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Truncate(tc.in, tc.n); got != tc.want {
				t.Errorf("Truncate(%q, %d) = %q, want %q", tc.in, tc.n, got, tc.want)
			}
		})
	}
}

func TestTruncateCutsLongStrings(t *testing.T) {
	checkTruncate(t, []truncateCase{
		{"one rune too long", "hello", 4, "hel\u2026"},
		{"far too long", "hello wide world", 6, "hello\u2026"},
		{"cut inside a word", "hello wide world", 8, "hello w\u2026"},
		{"limit of two", "hello", 2, "h\u2026"},
		{"three runes to two", "abc", 2, "a\u2026"},
	})
}

func TestTruncateReturnsShortStringsUnchanged(t *testing.T) {
	checkTruncate(t, []truncateCase{
		{"exactly the limit", "hello", 5, "hello"},
		{"one below the limit", "hello", 6, "hello"},
		{"far below the limit", "hello", 1000, "hello"},
		{"largest limit", "hello", math.MaxInt, "hello"},
		{"empty", "", 5, ""},
		{"empty with a limit of one", "", 1, ""},
		{"spaces are kept", "  a  b ", 7, "  a  b "},
		{"accented letters at the limit", "\u00e9t\u00e9", 3, "\u00e9t\u00e9"},
		{"three-byte letters at the limit", "東京都", 3, "東京都"},
		{"four-byte emoji at the limit", "\U0001F680\U0001F40D", 2, "\U0001F680\U0001F40D"},
		{"ellipsis already at the end", "hel\u2026", 4, "hel\u2026"},
	})
}

func TestTruncateLimitOfOne(t *testing.T) {
	checkTruncate(t, []truncateCase{
		{"two letters", "ab", 1, "\u2026"},
		{"many letters", "hello world", 1, "\u2026"},
		{"two three-byte letters", "東京", 1, "\u2026"},
		{"one ASCII letter fits", "a", 1, "a"},
		{"one accented letter fits", "\u00e9", 1, "\u00e9"},
		{"one emoji fits", "\U0001F680", 1, "\U0001F680"},
	})
}

func TestTruncateZeroOrNegativeLimit(t *testing.T) {
	checkTruncate(t, []truncateCase{
		{"zero", "hello", 0, ""},
		{"zero and empty", "", 0, ""},
		{"zero and one letter", "a", 0, ""},
		{"minus one", "hello", -1, ""},
		{"minus one and empty", "", -1, ""},
		{"minus one and non-ASCII", "東京都", -1, ""},
		{"negative beyond the length", "hello", -100, ""},
		{"smallest int", "hello", math.MinInt, ""},
		{"smallest int and empty", "", math.MinInt, ""},
	})
}

func TestTruncateCountsRunesNotBytes(t *testing.T) {
	checkTruncate(t, []truncateCase{
		{"two-byte letters", "\u00e9\u00e8\u00ea\u00eb", 3, "\u00e9\u00e8\u2026"},
		{"Cyrillic", "привет", 4, "при\u2026"},
		{"three-byte letters", "東京都庁", 3, "東京\u2026"},
		{"four-byte emoji", "\U0001F680\U0001F40D\U0001F525", 2, "\U0001F680\u2026"},
		{"accented letter just before the cut", "caf\u00e9 noir", 5, "caf\u00e9\u2026"},
		{"accented letter just after the cut", "caf\u00e9 noir", 4, "caf\u2026"},
	})
}

// TestTruncateKeepsTextBeforeTheCut checks that nothing before the cut is
// trimmed, collapsed or changed in case.
func TestTruncateKeepsTextBeforeTheCut(t *testing.T) {
	checkTruncate(t, []truncateCase{
		{"space before the cut", "hello world", 7, "hello \u2026"},
		{"leading and repeated spaces", "  a  b  c", 6, "  a  \u2026"},
		{"only spaces", "    ", 3, "  \u2026"},
		{"tab and newline", "a\t\nbc", 4, "a\t\n\u2026"},
		{"capitals and punctuation", "He, LLo!", 6, "He, L\u2026"},
		{"zero byte", "a\x00bc", 3, "a\x00\u2026"},
		{"ellipsis before the cut", "ab\u2026cd", 4, "ab\u2026\u2026"},
		{"three dots before the cut", "a...bc", 5, "a...\u2026"},
	})
}

// TestTruncateRunesShownAsOneCharacter checks that a group of runes displayed
// as one character is counted and cut rune by rune.
func TestTruncateRunesShownAsOneCharacter(t *testing.T) {
	checkTruncate(t, []truncateCase{
		{"combining mark counts", "cafe\u0301", 4, "caf\u2026"},
		{"combining mark fits", "cafe\u0301", 5, "cafe\u0301"},
		{"cut between a letter and its mark", "e\u0301ab", 2, "e\u2026"},
		{"flag", "\U0001F1EB\U0001F1F7!", 2, "\U0001F1EB\u2026"},
		{"joined emoji", "\U0001F469\u200d\U0001F4BB", 2, "\U0001F469\u2026"},
	})
}

// TestTruncateInvalidUTF8 checks that a string that fits is returned byte for
// byte, and that invalid bytes after the cut are dropped with the rest.
func TestTruncateInvalidUTF8(t *testing.T) {
	checkTruncate(t, []truncateCase{
		{"invalid byte in a string that fits", "a\xffb", 10, "a\xffb"},
		{"each invalid byte counts as one", "\xff\xfe", 2, "\xff\xfe"},
		{"cut-off rune at the limit", "caf\xc3", 4, "caf\xc3"},
		{"invalid bytes after the cut", "abc\xff\xfe", 3, "ab\u2026"},
		{"only invalid bytes and a limit of one", "\xff\xfe", 1, "\u2026"},
	})
}

// TestTruncateEveryLimit tries every limit around the length of strings that
// mix runes of one to four bytes.
func TestTruncateEveryLimit(t *testing.T) {
	for _, in := range []string{
		"",
		"a",
		"hello world",
		"a\u00e9\u6771\U0001F680 b\u0301Z",
		"\U0001F680\u6771\u00e9a",
	} {
		runes := []rune(in)
		for n := -3; n <= len(in)+3; n++ {
			want := in
			if n <= 0 {
				want = ""
			} else if n < len(runes) {
				want = string(runes[:n-1]) + "\u2026"
			}
			got := Truncate(in, n)
			if got != want {
				t.Errorf("Truncate(%q, %d) = %q, want %q", in, n, got, want)
			}
			if count := utf8.RuneCountInString(got); n > 0 && count > n {
				t.Errorf("Truncate(%q, %d) has %d runes, want at most %d", in, n, count, n)
			}
		}
	}
}

// TestTruncateEveryRune puts each valid rune just before and just after the
// cut, so no kind of character is split, dropped or changed.
func TestTruncateEveryRune(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !utf8.ValidRune(r) {
			continue
		}
		in := "a" + string(r) + "bc"
		if got, want := Truncate(in, 3), "a"+string(r)+"\u2026"; got != want {
			t.Fatalf("Truncate(%q, 3) = %q, want %q", in, got, want)
		}
		if got, want := Truncate(in, 2), "a\u2026"; got != want {
			t.Fatalf("Truncate(%q, 2) = %q, want %q", in, got, want)
		}
		if got := Truncate(in, 4); got != in {
			t.Fatalf("Truncate(%q, 4) = %q, want it unchanged", in, got)
		}
	}
}

func TestTruncateLongString(t *testing.T) {
	const groups = 5000
	in := strings.Repeat("a\u00e9\U0001F680", groups)

	if got := Truncate(in, 3*groups); got != in {
		t.Errorf("Truncate of %d runes to %d changed the string: got %d bytes, want %d bytes", 3*groups, 3*groups, len(got), len(in))
	}
	want := strings.Repeat("a\u00e9\U0001F680", groups-1) + "a\u00e9\u2026"
	if got := Truncate(in, 3*groups-1); !strings.HasSuffix(got, "\u2026") || utf8.RuneCountInString(got) != 3*groups-1 {
		t.Errorf("Truncate of %d runes to %d gave %d runes, want %d ending with an ellipsis", 3*groups, 3*groups-1, utf8.RuneCountInString(got), 3*groups-1)
	}
	if got := Truncate(in+"b", 3*groups); got != want {
		t.Errorf("Truncate of %d runes to %d is wrong: got %d bytes, want %d bytes", 3*groups+1, 3*groups, len(got), len(want))
	}
}

// TestExistingHelpersUnchangedBesideTruncate checks that the other helpers
// keep their results for input that Truncate also handles.
func TestExistingHelpersUnchangedBesideTruncate(t *testing.T) {
	cases := []struct {
		name, in, truncate, title, slug, reverse string
		words                                    int
	}{
		{"empty", "", "", "", "", "", 0},
		{"ASCII", "hello, World!", "hel\u2026", "Hello, World!", "hello-world", "!dlroW ,olleh", 2},
		{"accented", "\u00e9t\u00e9 n\u00e9", "\u00e9t\u00e9\u2026", "\u00c9t\u00e9 N\u00e9", "\u00e9t\u00e9-n\u00e9", "\u00e9n \u00e9t\u00e9", 2},
		{"extra spaces", " a  b ", " a \u2026", "A B", "a-b", " b  a ", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Truncate(tc.in, 4); got != tc.truncate {
				t.Errorf("Truncate(%q, 4) = %q, want %q", tc.in, got, tc.truncate)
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
