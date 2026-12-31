package text

import (
	"fmt"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

type titleCase struct {
	name, in, want string
}

func checkTitle(t *testing.T, cases []titleCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Title(tc.in); got != tc.want {
				t.Errorf("Title(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestTitleNonASCIIFirstLetter(t *testing.T) {
	checkTitle(t, []titleCase{
		{"accented Latin", "\u00e9cole", "\u00c9cole"},
		{"one letter", "\u00e9", "\u00c9"},
		{"every word", "\u00e9cole \u00fcber \u00f1and\u00fa", "\u00c9cole \u00dcber \u00d1and\u00fa"},
		{"beside ASCII words", "une \u00e9cole ici", "Une \u00c9cole Ici"},
		{"Greek", "ωμέγα", "Ωμέγα"},
		{"Cyrillic", "привет мир", "Привет Мир"},
		{"three-byte letter", "\u1ea1b", "\u1ea0b"},
		{"four-byte letter", "\U00010428b", "\U00010400b"},
		{"upper case and not title case", "\u01c6b", "\u01c4b"},
	})
}

// TestTitleUpperCaseOfOtherCharacters uses characters that have an upper-case
// form although unicode.IsLower is false for them.
func TestTitleUpperCaseOfOtherCharacters(t *testing.T) {
	checkTitle(t, []titleCase{
		{"title-case letter", "\u01c5b", "\u01c4b"},
		{"another title-case letter", "\u01f2b", "\u01f1b"},
		{"small Roman numeral", "\u2170b", "\u2160b"},
		{"circled letter", "\u24d0b", "\u24b6b"},
		{"combining mark", "\u0345b", "\u0399b"},
		{"in every word", "\u01c5b \u2170b", "\u01c4b \u2160b"},
	})
}

// TestTitleUpperCaseChangesLength uses letters whose upper-case form takes a
// different number of bytes, so the rest of the word must be found from the
// length of the original letter.
func TestTitleUpperCaseChangesLength(t *testing.T) {
	checkTitle(t, []titleCase{
		{"two bytes to one", "\u0131bc", "Ibc"},
		{"two bytes to three", "\u0250bc", "\u2c6fbc"},
		{"two bytes to one, nothing after", "\u0131", "I"},
		{"two bytes to three, nothing after", "\u0250", "\u2c6f"},
	})
}

func TestTitleFirstCharacterWithoutUpperCase(t *testing.T) {
	checkTitle(t, []titleCase{
		{"already upper case", "\u00c9cole", "\u00c9cole"},
		{"letters without case", "東京 大阪", "東京 大阪"},
		{"emoji", "\U0001F680fast", "\U0001F680fast"},
		{"digit outside ASCII", "\u0663b", "\u0663b"},
		{"non-ASCII punctuation before a letter", "\u00ab\u00e9cole\u00bb \u00bfqu\u00e9?", "\u00ab\u00e9cole\u00bb \u00bfqu\u00e9?"},
		{"ASCII punctuation before a letter", "(hello) (\u00e9cole)", "(hello) (\u00e9cole)"},
		{"replacement character in the input", "\ufffdabc", "\ufffdabc"},
	})
}

func TestTitleKeepsRestOfWord(t *testing.T) {
	checkTitle(t, []titleCase{
		{"capitals", "\u00e9COLE \u00fcBer", "\u00c9COLE \u00dcBer"},
		{"accented letters", "\u00e9l\u00e9gant\u00c9", "\u00c9l\u00e9gant\u00c9"},
		{"same letter twice", "\u00e9\u00e9", "\u00c9\u00e9"},
		{"hyphen and apostrophe", "\u00e9t\u00e9-\u00e9cole \u00e9'\u00e9", "\u00c9t\u00e9-\u00e9cole \u00c9'\u00e9"},
		{"combining mark", "e\u0301cole", "E\u0301cole"},
		{"invalid byte after a non-ASCII letter", "\u00e9\xffb", "\u00c9\xffb"},
		{"invalid byte after an ASCII letter", "a\xffb", "A\xffb"},
	})
}

func TestTitleWhitespace(t *testing.T) {
	checkTitle(t, []titleCase{
		{"empty", "", ""},
		{"only whitespace", " \t\r\n\u00a0\u3000", " \t\r\n\u00a0\u3000"},
		{"one space", " ", " "},
		{"kept around non-ASCII words", "  \u00e9cole \t\n \u00fcber  ", "  \u00c9cole \t\n \u00dcber  "},
		{"non-ASCII spaces", "\u00a0\u00e9cole\u3000\u00fcber\u00a0hello", "\u00a0\u00c9cole\u3000\u00dcber\u00a0Hello"},
	})
}

func TestTitleKeepsWhitespaceAtStartAndEnd(t *testing.T) {
	checkTitle(t, []titleCase{
		{"one space at the start", " hello", " Hello"},
		{"one space at the end", "hello ", "Hello "},
		{"several at both ends", "   hello world  ", "   Hello World  "},
		{"tab at the start", "\thello", "\tHello"},
		{"line break at the end", "hello world\n", "Hello World\n"},
		{"blank lines at both ends", "\n\nhello\n\n", "\n\nHello\n\n"},
		{"around one letter", " a ", " A "},
	})
}

func TestTitleKeepsWhitespaceBetweenWords(t *testing.T) {
	checkTitle(t, []titleCase{
		{"two spaces", "hello  world", "Hello  World"},
		{"tab", "hello\tworld", "Hello\tWorld"},
		{"line break", "hello\nworld", "Hello\nWorld"},
		{"Windows line break", "hello\r\nworld", "Hello\r\nWorld"},
		{"different spacing each time", "a  b\tc\nd   e", "A  B\tC\nD   E"},
		{"indented lines", "first line\n\tsecond  line\n\n    third line\n", "First Line\n\tSecond  Line\n\n    Third Line\n"},
		{"words that need no change", "Hello  42\t(world)", "Hello  42\t(world)"},
		{"first letters that change length", "\u0131bc  \u0250bc\t\u0131\n", "Ibc  \u2c6fbc\tI\n"},
	})
}

// TestTitleChangesWordsAfterUnchangedWords checks that a word that needs no
// change does not stop the words after it from being upper-cased.
func TestTitleChangesWordsAfterUnchangedWords(t *testing.T) {
	checkTitle(t, []titleCase{
		{"after a capital", "Hello  world", "Hello  World"},
		{"after one capital letter", "A  b", "A  B"},
		{"after a non-ASCII capital", "\u00c9cole  \u00fcber", "\u00c9cole  \u00dcber"},
		{"after a number", "42\thello", "42\tHello"},
		{"after punctuation", "(hello)\nworld", "(hello)\nWorld"},
		{"after letters without case", "東京  \u00e9cole", "東京  \u00c9cole"},
		{"after an emoji", "\U0001F680\r\nfast", "\U0001F680\r\nFast"},
		{"after several unchanged words", "Hello  World\t42\n(abc)  last", "Hello  World\t42\n(abc)  Last"},
		{"unchanged word in the middle", "one  Two\tthree", "One  Two\tThree"},
		{"with white space at both ends", "  Hello  world  ", "  Hello  World  "},
	})
}

// TestTitleEveryMixOfWords puts words that change and words that do not change
// in every order.
func TestTitleEveryMixOfWords(t *testing.T) {
	words := []struct{ in, want string }{
		{"hello", "Hello"},
		{"World", "World"},
		{"42", "42"},
		{"(abc)", "(abc)"},
		{"東京", "東京"},
		{"\u00e9cole", "\u00c9cole"},
		{"\u0131bc", "Ibc"},
		{"\u0250bc", "\u2c6fbc"},
		{"a\xffb", "A\xffb"},
		{"\xffab", "\ufffdab"},
	}
	for _, first := range words {
		for _, second := range words {
			for _, third := range words {
				in := first.in + "  " + second.in + "\t" + third.in
				want := first.want + "  " + second.want + "\t" + third.want
				if got := Title(in); got != want {
					t.Errorf("Title(%q) = %q, want %q", in, got, want)
				}
			}
		}
	}
}

// TestTitleKeepsBytesThatLookLikeWhitespace uses words that contain the bytes
// 0x85 and 0xA0, which are white space only when they are read as characters,
// and other characters inside a word that must not start a new one.
func TestTitleKeepsBytesThatLookLikeWhitespace(t *testing.T) {
	checkTitle(t, []titleCase{
		{"letter ending in 0xA0", "c\u00e0b  d", "C\u00e0b  D"},
		{"letter ending in 0x85", "c\u00c5b  d", "C\u00c5b  D"},
		{"invalid byte 0x85", "a\x85b  c", "A\x85b  C"},
		{"invalid byte 0xA0", "a\xa0b  c", "A\xa0b  C"},
		{"invalid byte before spaces", "a\xff  b", "A\xff  B"},
		{"replacement character inside a word", "a\ufffdb  c", "A\ufffdb  C"},
		{"zero-width space", "a\u200bb  c", "A\u200bb  C"},
	})
}

// TestTitleKeepsEveryWhitespaceCharacter puts every white space character at
// the start, between two words, twice in a row and at the end.
func TestTitleKeepsEveryWhitespaceCharacter(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !unicode.IsSpace(r) {
			continue
		}
		sp := string(r)
		in := sp + "ab" + sp + "cd" + sp + sp + "\u00e9f" + sp
		want := sp + "Ab" + sp + "Cd" + sp + sp + "\u00c9f" + sp
		if got := Title(in); got != want {
			t.Errorf("U+%04X: Title(%q) = %q, want %q", r, in, got, want)
		}
	}
}

// TestTitleEveryMixOfSpacing combines different spacing before, between and
// after two words.
func TestTitleEveryMixOfSpacing(t *testing.T) {
	spacing := []string{"", " ", "  ", "\t", "\n", "\r\n", " \t\n ", "\u00a0", "\u3000 "}
	for _, before := range spacing {
		for _, between := range spacing {
			if between == "" {
				continue
			}
			for _, after := range spacing {
				in := before + "\u00e9cole" + between + "xYz" + after
				want := before + "\u00c9cole" + between + "XYz" + after
				if got := Title(in); got != want {
					t.Errorf("Title(%q) = %q, want %q", in, got, want)
				}
			}
		}
	}
}

// TestTitleInvalidFirstByte checks that one invalid byte at the start of a
// word becomes U+FFFD and that the bytes after it are kept.
func TestTitleInvalidFirstByte(t *testing.T) {
	checkTitle(t, []titleCase{
		{"alone", "\xff", "\ufffd"},
		{"before letters", "\xffabc", "\ufffdabc"},
		{"two invalid bytes", "\xff\xfeabc", "\ufffd\xfeabc"},
		{"cut-off two-byte letter", "\xc3 abc", "\ufffd Abc"},
		{"cut-off three-byte letter", "\xe2\x82x", "\ufffd\x82x"},
		{"next word is still upper-cased", "\xffabc \u00e9cole", "\ufffdabc \u00c9cole"},
		{"after kept spacing", "  \xffabc\t\xfe\n", "  \ufffdabc\t\ufffd\n"},
	})
}

// TestTitleEveryASCIIFirstCharacter checks every ASCII character before two
// letters. A white space character is kept and the letter after it starts the
// word.
func TestTitleEveryASCIIFirstCharacter(t *testing.T) {
	const upper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const lower = "abcdefghijklmnopqrstuvwxyz"
	const spaces = " \t\n\v\f\r"

	for c := 0; c < 128; c++ {
		ch := string(rune(c))
		want := ch + "yZ"
		if i := strings.Index(lower, ch); i >= 0 {
			want = upper[i:i+1] + "yZ"
		} else if strings.Contains(spaces, ch) {
			want = ch + "YZ"
		}
		t.Run(fmt.Sprintf("0x%02x", c), func(t *testing.T) {
			in := ch + "yZ"
			if got := Title(in); got != want {
				t.Errorf("Title(%q) = %q, want %q", in, got, want)
			}
		})
	}
}

// TestTitleEveryFirstCharacter starts a word with every character that is not
// a space and compares the whole result, so no kind of character is missed.
func TestTitleEveryFirstCharacter(t *testing.T) {
	const rest = "yZ"
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !utf8.ValidRune(r) || unicode.IsSpace(r) {
			continue
		}
		in := string(r) + rest
		want := string(unicode.ToUpper(r)) + rest
		if got := Title(in); got != want {
			t.Fatalf("Title(%q) = %q, want %q", in, got, want)
		}
	}
}
