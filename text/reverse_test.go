package text

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

type reverseCase struct {
	name, in, want string
}

func checkReverse(t *testing.T, cases []reverseCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Reverse(tc.in); got != tc.want {
				t.Errorf("Reverse(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// reverseDoc returns the doc comment of Reverse in text.go, with each run of
// white space turned into one space so that line breaks do not matter.
func reverseDoc(t *testing.T) string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "text.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse text.go: %v", err)
	}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "Reverse" {
			return strings.Join(strings.Fields(fn.Doc.Text()), " ")
		}
	}
	t.Fatal("text.go has no function Reverse")
	return ""
}

// TestReverseDocDescribesSpacingAndCase checks that the doc comment callers read
// says what Reverse, Title and Slug each do with white space and case, and still
// says that Reverse works on single runes.
func TestReverseDocDescribesSpacingAndCase(t *testing.T) {
	doc := reverseDoc(t)
	for _, tc := range []struct {
		name, want string
	}{
		{"Reverse keeps both", "White space and case are kept: nothing is trimmed, collapsed or changed in case."},
		{"Title keeps white space only", "Title also keeps white space, but upper-cases the start of each word."},
		{"Slug keeps neither", "Slug keeps neither: it drops white space at the ends, puts one hyphen between words and lower-cases letters."},
		{"order of runes is still described", "Reverse returns s with its runes in the opposite order."},
		{"single runes are still described", "It works on single runes, not on bytes or on displayed characters: combining marks, joined emoji, flags and similar groups get no special handling, and their runes are reversed one by one."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(doc, tc.want) {
				t.Errorf("doc comment of Reverse = %q, want it to contain %q", doc, tc.want)
			}
		})
	}
}

func TestReverseASCII(t *testing.T) {
	checkReverse(t, []reverseCase{
		{"odd length", "abc", "cba"},
		{"even length", "abcd", "dcba"},
		{"two letters", "ab", "ba"},
		{"palindrome", "level", "level"},
		{"repeated letters", "aabbb", "bbbaa"},
	})
}

func TestReverseEmptyAndSingle(t *testing.T) {
	checkReverse(t, []reverseCase{
		{"empty", "", ""},
		{"one ASCII letter", "a", "a"},
		{"one accented letter", "\u00e9", "\u00e9"},
		{"one emoji", "\U0001F680", "\U0001F680"},
		{"one space", " ", " "},
	})
}

func TestReverseMultiByteRunes(t *testing.T) {
	checkReverse(t, []reverseCase{
		{"accented letter last", "n\u00e9", "\u00e9n"},
		{"accented letter first", "\u00e9cole", "eloc\u00e9"},
		{"accented letter in the middle", "a\u00e9b", "b\u00e9a"},
		{"Cyrillic", "привет", "тевирп"},
		{"three-byte letters", "東京都", "都京東"},
		{"four-byte emoji", "go\U0001F680\U0001F40D", "\U0001F40D\U0001F680og"},
		{"runes of every length", "a\u00e9\u6771\U0001F680", "\U0001F680\u6771\u00e9a"},
		{"replacement character in the input", "a\ufffdb\u00e9", "\u00e9b\ufffda"},
	})
}

// TestReverseKeepsEveryCharacter checks that Reverse trims and collapses nothing
// and changes no letter's case. Title also keeps white space, but upper-cases
// the start of each word. Slug keeps neither: it drops white space at the ends,
// puts one hyphen between words and lower-cases letters.
func TestReverseKeepsEveryCharacter(t *testing.T) {
	checkReverse(t, []reverseCase{
		{"words", "hello world", "dlrow olleh"},
		{"spaces at the ends and repeated", "  a  b ", " b  a  "},
		{"tabs and newlines", "a\tb\r\n", "\n\rb\ta"},
		{"no-break space", "a\u00a0bc", "cb\u00a0a"},
		{"capitals", "HeLLo", "oLLeH"},
		{"punctuation and digits", "(a-1, b)!", "!)b ,1-a("},
		{"zero byte", "a\x00b\x00", "\x00b\x00a"},
	})
}

// TestReverseCombiningMarks checks that a combining mark moves as a rune of its
// own and is not kept beside its base letter.
func TestReverseCombiningMarks(t *testing.T) {
	checkReverse(t, []reverseCase{
		{"mark at the end", "cafe\u0301", "\u0301efac"},
		{"mark in the middle", "ne\u0301x", "x\u0301en"},
		{"two marks on one letter", "a\u0323\u0302b", "b\u0302\u0323a"},
	})
}

// TestReverseRunesShownAsOneCharacter checks that the runes of a group that is
// displayed as one character are reversed one by one, not kept as a block.
func TestReverseRunesShownAsOneCharacter(t *testing.T) {
	checkReverse(t, []reverseCase{
		{"joined emoji between letters", "A\U0001F469\u200d\U0001F4BBB", "B\U0001F4BB\u200d\U0001F469A"},
		{"joined emoji alone", "\U0001F469\u200d\U0001F4BB", "\U0001F4BB\u200d\U0001F469"},
		{"three joined emoji", "\U0001F468\u200d\U0001F469\u200d\U0001F467", "\U0001F467\u200d\U0001F469\u200d\U0001F468"},
		{"joined emoji with a variation selector", "\u2764\ufe0f\u200d\U0001F525", "\U0001F525\u200d\ufe0f\u2764"},
		{"emoji with a skin tone", "\U0001F44D\U0001F3FD!", "!\U0001F3FD\U0001F44D"},
		{"variation selector", "\u2764\ufe0fx", "x\ufe0f\u2764"},
		{"keycap", "1\ufe0f\u20e3", "\u20e3\ufe0f1"},
		{"flag", "\U0001F1EB\U0001F1F7", "\U0001F1F7\U0001F1EB"},
		{"two flags", "\U0001F1EB\U0001F1F7\U0001F1E9\U0001F1EA", "\U0001F1EA\U0001F1E9\U0001F1F7\U0001F1EB"},
		{"flag made with tags", "\U0001F3F4\U000E0067\U000E0062\U000E007F", "\U000E007F\U000E0062\U000E0067\U0001F3F4"},
		{"Hangul syllable in parts", "\u1112\u1161\u11ab", "\u11ab\u1161\u1112"},
		{"Devanagari conjunct", "\u0915\u094d\u0937\u093f", "\u093f\u0937\u094d\u0915"},
		{"carriage return and newline", "a\r\nb", "b\n\ra"},
	})
}

// TestReverseEveryMixOfJoiningRunes tries every ordered group of three from
// runes that join, modify or attach to their neighbours, so no pairing of them
// is treated as a unit.
func TestReverseEveryMixOfJoiningRunes(t *testing.T) {
	runes := []rune{
		'a', ' ', '\r', '\n',
		'\u0301', '\u0600', '\u0915', '\u094d', '\u0903',
		'\u1112', '\u1161', '\u11ab', '\uac00',
		'\u200c', '\u200d', '\u202e', '\u2060', '\u20e3', '\ufe0f',
		'\U0001F1EB', '\U0001F1F7', '\U0001F3FD', '\U0001F469', '\U0001F4BB',
		'\U000E0067', '\U000E007F',
	}
	for _, x := range runes {
		for _, y := range runes {
			for _, z := range runes {
				in := string(x) + string(y) + string(z)
				want := string(z) + string(y) + string(x)
				if got := Reverse(in); got != want {
					t.Fatalf("Reverse(%+q) = %+q, want %+q", in, got, want)
				}
			}
		}
	}
}

func TestReverseLongString(t *testing.T) {
	const n = 5000
	in := strings.Repeat("a\u00e9\U0001F680", n)
	want := strings.Repeat("\U0001F680\u00e9a", n)
	if got := Reverse(in); got != want {
		t.Errorf("Reverse of %d runes is wrong: got %d bytes, want %d bytes", 3*n, len(got), len(want))
	}
}

// TestReverseEveryRune puts each valid rune between two others, so no kind of
// character is split, dropped or changed.
func TestReverseEveryRune(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !utf8.ValidRune(r) {
			continue
		}
		in := "a" + string(r) + "\u00e9"
		want := "\u00e9" + string(r) + "a"
		if got := Reverse(in); got != want {
			t.Fatalf("Reverse(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestReverseTwiceGivesTheOriginal(t *testing.T) {
	for _, in := range []string{
		"",
		"abc",
		"  Hello,  World! ",
		"n\u00e9e\u0301 東京 \U0001F680",
		"A\U0001F469\u200d\U0001F4BBB",
	} {
		if got := Reverse(Reverse(in)); got != in {
			t.Errorf("Reverse(Reverse(%q)) = %q, want the original", in, got)
		}
	}
}
