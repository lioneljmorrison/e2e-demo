package text

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

// titleDoc returns the doc comment of Title as one line, so that the tests do
// not depend on where its lines break.
func titleDoc(t *testing.T) string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "text.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse text.go: %v", err)
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Recv == nil && fn.Name.Name == "Title" {
			return strings.Join(strings.Fields(fn.Doc.Text()), " ")
		}
	}
	t.Fatal("text.go does not declare Title")
	return ""
}

func TestTitleDocStatesTheRule(t *testing.T) {
	doc := titleDoc(t)
	for _, tc := range []struct{ name, want string }{
		{"first rune", "Title upper-cases the first rune of each whitespace-delimited word in s."},
		{"punctuation and digits", "A word that begins with punctuation or a digit is therefore unchanged:"},
		{"white space", "White space is kept as it was: spaces, tabs, line breaks and other unicode.IsSpace characters are copied unchanged, wherever they are in the text."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(doc, tc.want) {
				t.Errorf("doc comment of Title = %q, want it to contain %q", doc, tc.want)
			}
		})
	}
}

// TestTitleDocDropsFirstLetter checks that the old claim is gone and not only
// followed by a correction.
func TestTitleDocDropsFirstLetter(t *testing.T) {
	if doc := titleDoc(t); strings.Contains(strings.ToLower(doc), "first letter") {
		t.Errorf("doc comment of Title = %q, want no mention of the first letter", doc)
	}
}

// TestTitleDocExamples checks that each word the comment gives as unchanged is
// in the comment and is really returned unchanged.
func TestTitleDocExamples(t *testing.T) {
	doc := titleDoc(t)
	for _, tc := range []struct{ name, word string }{
		{"punctuation", "(hello)"},
		{"digit", "3rd"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if quoted := strconv.Quote(tc.word); !strings.Contains(doc, quoted) {
				t.Errorf("doc comment of Title = %q, want it to contain %s", doc, quoted)
			}
			if got := Title(tc.word); got != tc.word {
				t.Errorf("Title(%q) = %q, want it unchanged", tc.word, got)
			}
		})
	}
}
