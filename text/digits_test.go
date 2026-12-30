package text

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

type digitCase struct {
	name string
	in   string
	want int
}

func checkDigits(t *testing.T, cases []digitCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CountDigits(tc.in); got != tc.want {
				t.Errorf("CountDigits(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}

func TestCountDigitsBasic(t *testing.T) {
	checkDigits(t, []digitCase{
		{"empty", "", 0},
		{"one digit", "7", 1},
		{"lowest digit", "0", 1},
		{"highest digit", "9", 1},
		{"every digit", "0123456789", 10},
		{"every digit in reverse", "9876543210", 10},
		{"digit written twice", "11", 2},
		{"digit written three times", "111", 3},
		{"only zeros", "0000", 4},
		{"digits between letters", "a1b2c3d", 3},
		{"digits in a phrase", "room 101, floor 2", 4},
	})
}

func TestCountDigitsAtStartAndEnd(t *testing.T) {
	checkDigits(t, []digitCase{
		{"digit at the start", "1abc", 1},
		{"digit at the end", "abc1", 1},
		{"digits at both ends", "1abc2", 2},
		{"digit only in the middle", "ab5cd", 1},
		{"lowest digit at both ends", "0abc0", 2},
		{"highest digit at both ends", "9abc9", 2},
		{"several digits at both ends", "12ab345", 5},
		{"digit before a newline", "8\n", 1},
		{"digit inside spaces", " 8 ", 1},
		{"digit before a non-ASCII letter", "4\u00e9", 1},
		{"digit after a non-ASCII letter", "\u00e94", 1},
		{"digits around non-ASCII letters", "4\u6771\u4eac5", 2},
	})
}

func TestCountDigitsNoDigits(t *testing.T) {
	checkDigits(t, []digitCase{
		{"lowercase letters", "abcdefghijklmnopqrstuvwxyz", 0},
		{"uppercase letters", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", 0},
		{"letters that look like digits", "OolIZSB", 0},
		{"number words", "one two three", 0},
		{"characters just outside the digits", "/:", 0},
		{"punctuation and symbols", "!?.,-_&*()[]{}+", 0},
		{"whitespace", " \t\n\r\v\f", 0},
		{"zero byte", "\x00", 0},
		{"replacement character", "\ufffd", 0},
	})
}

func TestCountDigitsCountsDigitsNotNumbers(t *testing.T) {
	checkDigits(t, []digitCase{
		{"negative number", "-12", 2},
		{"decimal number", "+3.14", 3},
		{"thousands separators", "1,000,000", 7},
		{"exponent", "1e10", 3},
		{"hexadecimal letters", "0xFF", 1},
		{"date", "2001-02-03", 8},
		{"numbers separated by spaces", "10 20 30", 6},
	})
}

func TestCountDigitsOtherScripts(t *testing.T) {
	checkDigits(t, []digitCase{
		{"Arabic-Indic digits", "\u0660\u0661\u0669", 0},
		{"extended Arabic-Indic digits", "\u06f0\u06f1\u06f9", 0},
		{"Devanagari digits", "\u0966\u0967\u096f", 0},
		{"fullwidth digits", "\uff10\uff11\uff19", 0},
		{"mathematical bold digits", "\U0001D7CE\U0001D7CF\U0001D7D7", 0},
		{"superscripts", "\u00b9\u00b2\u00b3", 0},
		{"vulgar fraction", "\u00bd", 0},
		{"Roman numeral", "\u2167", 0},
		{"circled digit", "\u2460", 0},
		{"Chinese numerals", "\u4e00\u4e8c\u4e09", 0},
		{"other digits between plain digits", "1\u06632", 2},
		{"plain digit between other digits", "\uff115\u0967", 1},
		{"superscript after a plain digit", "6\u00b2", 1},
	})
}

func TestCountDigitsRunesNotBytes(t *testing.T) {
	checkDigits(t, []digitCase{
		{"accented letters", "\u00e9t\u00e9", 0},
		{"three-byte letters", "\u6771\u4eac", 0},
		{"emoji", "\U0001F680\U0001F40D", 0},
		{"code points ending in a digit's byte value", "\u0130\u0131\u0139", 0},
		{"plain digits between runes of every length", "\u00e91\u67712\U0001F6803", 3},
		{"combining mark after a digit", "1\u0301", 1},
		{"combining mark before a digit", "\u03011", 1},
		{"keycap sequence", "1\ufe0f\u20e3", 1},
	})
}

func TestCountDigitsInvalidUTF8(t *testing.T) {
	checkDigits(t, []digitCase{
		{"lone invalid byte", "\xff", 0},
		{"two invalid bytes", "\xff\xfe", 0},
		{"digit byte with the high bit set", "\xb1", 0},
		{"invalid bytes around a digit", "\xff1\xfe", 1},
		{"invalid byte between digits", "1\x802", 2},
		{"cut-off rune at the end", "12\xc3", 2},
		{"cut-off two-byte rune before a digit", "\xc31", 1},
		{"cut-off three-byte rune before a digit", "\xe2\x821", 1},
		{"cut-off four-byte rune before a digit", "\xf0\x9f\x9a1", 1},
		{"replacement character between digits", "1\ufffd2", 2},
		{"zero byte between digits", "1\x002", 2},
	})
}

// TestCountDigitsEveryByte puts each byte value alone and between two digits,
// so that invalid bytes neither count nor hide the digits beside them.
func TestCountDigitsEveryByte(t *testing.T) {
	for c := 0; c < 256; c++ {
		one := string([]byte{byte(c)})
		want := 0
		if strings.Contains("0123456789", one) {
			want = 1
		}
		if got := CountDigits(one); got != want {
			t.Errorf("CountDigits(%q) = %d, want %d", one, got, want)
		}
		in := "1" + one + "2"
		if got := CountDigits(in); got != want+2 {
			t.Errorf("CountDigits(%q) = %d, want %d", in, got, want+2)
		}
	}
}

// TestCountDigitsEveryRune puts each valid rune between a letter and a digit,
// so no character outside 0 to 9 is counted.
func TestCountDigitsEveryRune(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !utf8.ValidRune(r) {
			continue
		}
		want := 1
		switch r {
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			want = 2
		}
		in := "a" + string(r) + "1"
		if got := CountDigits(in); got != want {
			t.Fatalf("CountDigits(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestCountDigitsLongText(t *testing.T) {
	const groups = 5000
	checkDigits(t, []digitCase{
		{"mixed groups", strings.Repeat("1a\u00e92\u0663 ", groups), 2 * groups},
		{"only digits", strings.Repeat("0123456789", groups), 10 * groups},
		{"no digits", strings.Repeat("abc\u00e9\u0663 ", groups), 0},
	})
}

// TestExistingHelpersUnchangedBesideCountDigits checks that the other helpers
// keep their results on inputs that hold digits.
func TestExistingHelpersUnchangedBesideCountDigits(t *testing.T) {
	cases := []struct {
		name, in             string
		digits, vowels       int
		title, slug, reverse string
		truncate             string
		words                int
		palindrome           bool
	}{
		{"empty", "", 0, 0, "", "", "", "", 0, true},
		{"ASCII", "room 101, floor 2", 4, 4, "Room 101, Floor 2", "room-101-floor-2", "2 roolf ,101 moor", "roo\u2026", 4, false},
		{"extra spaces", " 1  b2 ", 2, 0, "1 B2", "1-b2", " 2b  1 ", " 1 \u2026", 2, false},
		{"non-ASCII digit", "a\u06631 b", 1, 1, "A\u06631 B", "a\u06631-b", "b 1\u0663a", "a\u06631\u2026", 2, false},
		{"digit palindrome", "12321", 5, 0, "12321", "12321", "12321", "123\u2026", 1, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CountDigits(tc.in); got != tc.digits {
				t.Errorf("CountDigits(%q) = %d, want %d", tc.in, got, tc.digits)
			}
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
			if got := Truncate(tc.in, 4); got != tc.truncate {
				t.Errorf("Truncate(%q, 4) = %q, want %q", tc.in, got, tc.truncate)
			}
			if got := WordCount(tc.in); got != tc.words {
				t.Errorf("WordCount(%q) = %d, want %d", tc.in, got, tc.words)
			}
			if got := Palindrome(tc.in); got != tc.palindrome {
				t.Errorf("Palindrome(%q) = %v, want %v", tc.in, got, tc.palindrome)
			}
		})
	}
}
