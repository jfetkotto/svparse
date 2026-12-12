package lexer

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/token"
)

// A macro's text runs past a block comment over several lines when a
// backslash follows it (LRM 22.5.1), so later line comments ending in a
// backslash must still continue it.
func TestLexDefineContinuesPastMultiLineBlockComment(t *testing.T) {
	for name, tail := range map[string]string{
		"direct":              "\\",
		"spaces and tab":      " \t \\",
		"line comment":        " // why \\",
		"block comment":       " /* x */ \\",
		"another multi-line":  " /*\\\n*/\\",
		"line comment, tight": "//\\",
	} {
		t.Run(name, func(t *testing.T) {
			for _, eol := range []string{"\n", "\r\n"} {
				src := "`define M\\\n/*\\\ntext\\\n*/" + tail + "\na // note \\\nb\nc // done \\\n"
				toks, errs := Lex(strings.ReplaceAll(src, "\n", eol))
				if len(errs) != 0 {
					t.Fatalf("errors: %+v", errs)
				}
				var got []string
				for _, tok := range toks {
					switch tok.Kind {
					case token.KindLineContinuation:
						got = append(got, `\`)
					case token.KindEOF:
					default:
						got = append(got, tok.Text)
					}
				}
				// The comment after "c" is outside the macro, so it keeps its backslash.
				want := `define M \ \ a \ b c`
				if s := strings.Join(got, " "); s != want {
					t.Errorf("eol %q: tokens %q, want %q", eol, s, want)
				}
			}
		})
	}
}

// A line break inside a block comment with nothing continuing it ends the
// macro, so a line comment after code on the closing line is an ordinary one.
func TestLexDefineEndsAtUncontinuedBlockComment(t *testing.T) {
	for _, src := range []string{
		"`define M 1 /*\n*/ x // c \\\ny",
		"`define M 1 /*\n*/\nx // c \\\ny",
		"`define M 1 /*\n*/ /* z */ x // c \\\ny",
	} {
		toks, _ := Lex(src)
		for _, tok := range toks {
			if tok.Kind == token.KindLineContinuation {
				t.Errorf("%q: unexpected continuation at line %d", src, tok.Line)
			}
		}
	}
}

// A define that starts on the closing line of such a comment is its own
// macro.
func TestLexDefineAfterUncontinuedBlockComment(t *testing.T) {
	toks, errs := Lex("`define A 1 /*\n*/ `define B x // c \\\ny")
	if len(errs) != 0 {
		t.Fatalf("errors: %+v", errs)
	}
	for _, tok := range toks {
		if tok.Kind == token.KindLineContinuation {
			return
		}
	}
	t.Error("the second define's line comment did not continue it")
}
