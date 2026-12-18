package parser

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/token"
)

// BenchmarkNonANSIPorts parses a module with n ports in the non-ANSI style
// (LRM 23.2.2.3), as generated netlists are written: each body declaration
// is matched to its header port by name.
func BenchmarkNonANSIPorts(b *testing.B) {
	for _, n := range []int{1000, 4000} {
		var sb strings.Builder
		sb.WriteString("module m(")
		for i := range n {
			if i > 0 {
				sb.WriteString(", ")
			}
			fmt.Fprintf(&sb, "p%d", i)
		}
		sb.WriteString(");\n")
		for i := range n {
			fmt.Fprintf(&sb, "  input wire [3:0] p%d;\n", i)
		}
		sb.WriteString("endmodule\n")
		benchParse(b, fmt.Sprint(n), sb.String(), false)
	}
}

// BenchmarkUnmatchedParenAssert parses damaged input, a statement followed by
// n unmatched ")" each before an "assert": deciding whether an "assert" after
// a ")" starts a statement looks for the "(" that the ")" closes.
func BenchmarkUnmatchedParenAssert(b *testing.B) {
	for _, n := range []int{2000, 8000} {
		src := "module m; initial x" + strings.Repeat(" ) assert", n) + "\nendmodule\n"
		benchParse(b, fmt.Sprint(n), src, true)
	}
}

func benchParse(b *testing.B, name, src string, errsOK bool) {
	toks, _ := preprocessor.Preprocess("bench.sv", src, nil)
	b.Run(name, func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if _, errs := Parse("bench.sv", toks); len(errs) != 0 && !errsOK {
				b.Fatal(errs[0])
			}
		}
	})
}

// openParen pairs a ")" with the "(" that looking back from it, counting
// parentheses, would find: the nearest "(" with balanced parentheses between.
func FuzzOpenParenMatchesScan(f *testing.F) {
	for _, s := range []string{"(())", ")(", "())(", "((a)b)c)", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var toks []preprocessor.Token
		for _, r := range s {
			k := token.KindIdent
			switch r {
			case '(':
				k = token.KindLParen
			case ')':
				k = token.KindRParen
			}
			toks = append(toks, preprocessor.Token{Token: token.Token{Kind: k}})
		}
		p := &parser{toks: toks}
		for j := range toks {
			want := -1
			if toks[j].Kind == token.KindRParen {
				depth := 0
			scan:
				for i := j; i >= 0; i-- {
					switch toks[i].Kind {
					case token.KindRParen:
						depth++
					case token.KindLParen:
						depth--
						if depth == 0 {
							want = i
							break scan
						}
					}
				}
			}
			if got := p.openParen(j); got != want {
				t.Fatalf("%q: ) at %d pairs with %d, want %d", s, j, got, want)
			}
		}
	})
}
