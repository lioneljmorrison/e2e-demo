package text

import (
	"fmt"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

type palindromeCase struct {
	name, in string
	want     bool
}

func checkPalindrome(t *testing.T, cases []palindromeCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Palindrome(tc.in); got != tc.want {
				t.Errorf("Palindrome(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestPalindromeASCII(t *testing.T) {
	checkPalindrome(t, []palindromeCase{
		{"single letter", "a", true},
		{"two equal letters", "aa", true},
		{"two different letters", "ab", false},
		{"odd length word", "level", true},
		{"even length word", "noon", true},
		{"repeated letters", "aabbb", false},
		{"not a palindrome", "hello", false},
		{"first and last match but middle does not", "abca", false},
		{"spaces inside", "nurses run", true},
		{"spaces and punctuation", "A man, a plan, a canal: Panama", true},
		{"punctuation between every letter", "a-b-c-b-a", true},
		{"punctuation at both ends", "!!level??", true},
		{"punctuation cannot hide a mismatch", "a b, c", false},
	})
}

func TestPalindromeMixedCase(t *testing.T) {
	checkPalindrome(t, []palindromeCase{
		{"mixed case odd", "RaceCar", true},
		{"mixed case even", "MadAm", true},
		{"all capitals", "LEVEL", true},
		{"capitals in a phrase", "Was it a car or a cat I saw?", true},
		{"word written with capitals", "ROCKET", false},
		{"capitals and punctuation", "No 'x' in Nixon", true},
		{"mixed case with ASCII digits", "A1b1a", true},
		{"mixed case with non-ASCII letters", "\u00c9t\u00e9 \u00e9t\u00c9", true},
		{"mixed case Cyrillic", "А роза упала на лапу Азора", true},
	})
}

func TestPalindromeNonPalindromes(t *testing.T) {
	checkPalindrome(t, []palindromeCase{
		{"two letters", "ab", false},
		{"four distinct letters", "abcda", false},
		{"digits out of order", "1234", false},
		{"one extra letter at the end", "racecarx", false},
		{"accented letters", "\u00e9cole \u00e9t\u00e9", false},
		{"accented capitals", "\u00c9COLE \u00c9T\u00c9", false},
		{"Cyrillic capitals", "ПРИВЕТ МИР", false},
	})
}

func TestPalindromeEmptyAndNothingToKeep(t *testing.T) {
	checkPalindrome(t, []palindromeCase{
		{"empty", "", true},
		{"one space", " ", true},
		{"ASCII whitespace only", " \t\r\n\v\f", true},
		{"non-ASCII whitespace only", "\u00a0\u3000\u2003\u2028", true},
		{"only punctuation", "!?.,-&", true},
		{"punctuation and spaces", " !! -- ?? ", true},
		{"emoji only", "\U0001F680\U0001F40D", true},
		{"combining marks only", "\u0301\u0323", true},
		{"numbers that are not decimal digits", "\u00b2 \u00bd \u2167", true},
		{"replacement character", "\ufffd", true},
		{"only invalid bytes", "\xff\xfe", true},
		{"zero bytes", "\x00\x00", true},
	})
}

func TestPalindromeDigits(t *testing.T) {
	checkPalindrome(t, []palindromeCase{
		{"single digit", "7", true},
		{"repeated digits", "77", true},
		{"digit palindrome", "12321", true},
		{"digits with punctuation", "1, 2 - 3 - 2, 1", true},
		{"digits out of order", "12345", false},
		{"digits mixed with letters", "a1b2b1a", true},
		{"digits mixed with letters out of order", "a1b2c1a", false},
		{"digits outside ASCII", "\u0663\u0664\u0663", true},
		{"digits outside ASCII out of order", "\u0663\u0664", false},
		{"mixed ASCII and non-ASCII digits", "1\u06632\u06631", true},
		{"vulgar fraction is not a digit", "ab\u00bda", true},
		{"Roman numeral is not a digit", "ab\u2167a", true},
		{"superscript is not a digit", "ab\u00b2a", true},
	})
}

func TestPalindromeRunesNotBytes(t *testing.T) {
	checkPalindrome(t, []palindromeCase{
		{"two-byte letters equal", "\u00e9\u00e9", true},
		{"two-byte letters different", "\u00e9\u00e8", false},
		{"mixed case two-byte letters", "\u00c9a\u00e9", true},
		{"three-byte letters", "\u6771\u4eac\u6771", true},
		{"three-byte letters out of order", "\u6771\u4eac", false},
		{"four-byte letter case folds to another letter", "\U00010400\u00e9\U00010428", true},
		{"runes of every length", "a\u00e9\u6771\U0001F680\u6771\u00e9a", true},
	})
}

// TestPalindromeToLowerNotCaseFold checks that case is normalized with
// unicode.ToLower, not with full Unicode case folding.
func TestPalindromeToLowerNotCaseFold(t *testing.T) {
	checkPalindrome(t, []palindromeCase{
		{"Greek final sigma and small sigma", "\u03a3\u03c2", false},
		{"Greek capital sigma and small sigma", "\u03a3\u03c3", true},
		{"single Greek final sigma", "\u03c2", true},
	})
}

func TestPalindromeIgnoredRunes(t *testing.T) {
	checkPalindrome(t, []palindromeCase{
		{"spaces and tabs", "a \t b \n a", true},
		{"non-ASCII spaces", "a\u00a0b\u3000a", true},
		{"ASCII punctuation", "a, b; c : b, a", true},
		{"non-ASCII punctuation", "a\u00abe\u00bba", true},
		{"combining mark", "ab\u0301a", true},
		{"zero-width joiner and variation selector", "ab\u200d\ufe0fa", true},
		{"joined emoji", "a\U0001F469\u200d\U0001F4BBba", true},
		{"flag", "ab\U0001F1EB\U0001F1F7a", true},
		{"control characters", "a\x00b\x1fa", true},
		{"invalid byte between letters", "ab\xffa", true},
		{"cut-off rune", "ab\xc3a", true},
		{"invalid byte does not hide a mismatch", "a\xffb", false},
		{"replacement character in the input", "ab\ufffda", true},
		{"invalid bytes beside letters", "ab\xff\xfea", true},
	})
}

// TestPalindromeEveryASCIICharacter puts each ASCII character between a
// symmetric pair of letters, so that only letters and digits taking part in the
// comparison can break the palindrome.
func TestPalindromeEveryASCIICharacter(t *testing.T) {
	for c := 0; c < 128; c++ {
		r := rune(c)
		want := true
		if (unicode.IsLetter(r) || unicode.IsDigit(r)) && unicode.ToLower(r) != 'b' {
			want = false
		}
		in := "ab" + string(r) + "a"
		t.Run(fmt.Sprintf("0x%02x", c), func(t *testing.T) {
			if got := Palindrome(in); got != want {
				t.Errorf("Palindrome(%q) = %v, want %v", in, got, want)
			}
		})
	}
}

// TestPalindromeEveryRune puts each valid rune between two letters and inside a
// longer pair, so no kind of character is missed or split into bytes.
func TestPalindromeEveryRune(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !utf8.ValidRune(r) {
			continue
		}
		want := true
		if (unicode.IsLetter(r) || unicode.IsDigit(r)) && unicode.ToLower(r) != 'b' {
			want = false
		}
		in := "ab" + string(r) + "a"
		if got := Palindrome(in); got != want {
			t.Fatalf("Palindrome(%q) = %v, want %v", in, got, want)
		}
		if got := Palindrome("a" + string(r) + "a"); !got {
			t.Fatalf("Palindrome(%q) = false, want true", "a"+string(r)+"a")
		}
	}
}

func TestPalindromeLongString(t *testing.T) {
	const n = 5000
	pal := strings.Repeat("A\u00c9,", n) + strings.Repeat(",\u00e9a", n)
	if got := Palindrome(pal); !got {
		t.Errorf("Palindrome of a long symmetric string = false, want true")
	}
	notPal := strings.Repeat("A\u00c9", n) + "B"
	if got := Palindrome(notPal); got {
		t.Errorf("Palindrome of a long asymmetric string = true, want false")
	}
}

// TestExistingHelpersUnchangedBesidePalindrome checks that the other helpers
// keep their results on inputs that Palindrome also handles.
func TestExistingHelpersUnchangedBesidePalindrome(t *testing.T) {
	cases := []struct {
		name, in   string
		palindrome bool
		title      string
		slug       string
		reverse    string
		truncate   string
		words      int
	}{
		{"empty", "", true, "", "", "", "", 0},
		{"ASCII", "hello, World!", false, "Hello, World!", "hello-world", "!dlroW ,olleh", "hel\u2026", 2},
		{"extra spaces", " a  b ", false, "A B", "a-b", " b  a ", " a \u2026", 2},
		{"accented", "\u00e9t\u00e9 n\u00e9", false, "\u00c9t\u00e9 N\u00e9", "\u00e9t\u00e9-n\u00e9", "\u00e9n \u00e9t\u00e9", "\u00e9t\u00e9\u2026", 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Palindrome(tc.in); got != tc.palindrome {
				t.Errorf("Palindrome(%q) = %v, want %v", tc.in, got, tc.palindrome)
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
		})
	}
}
