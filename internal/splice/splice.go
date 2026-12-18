// Package splice finds the source tokens a test may cut, drop or insert beside,
// to check what the parser does with text that is being typed.
package splice

import (
	"strings"

	"github.com/jfetkotto/svparse/v2/lexer"
	"github.com/jfetkotto/svparse/v2/token"
)

// Span is one source token and the byte range it occupies.
type Span struct {
	Start, End int
	Tok        token.Token
}

// Tokens locates the tokens of src that a mutation may touch. Left out are
// compiler directive lines and everything between a conditional and its
// `endif, which are the preprocessor's business, and attribute instances
// (LRM 5.12), which the tree does not keep.
func Tokens(src string) []Span {
	toks, _ := lexer.Lex(src)
	starts := []int{0}
	for i, c := range src {
		if c == '\n' {
			starts = append(starts, i+1)
		}
	}
	var out []Span
	continued := false
	directive := map[int]bool{}
	depth := 0
	for n, l := range strings.Split(src, "\n") {
		depth += strings.Count(l, "`ifdef") + strings.Count(l, "`ifndef")
		if depth > 0 {
			directive[n] = true
			depth -= strings.Count(l, "`endif")
		}
		if continued || strings.Contains(l, "`") {
			directive[n] = true
			continued = strings.HasSuffix(strings.TrimRight(l, "\r"), "\\")
		}
	}
	attribute := false
	for _, t := range toks {
		switch t.Text {
		case "(*":
			attribute = true
		case "*)":
			attribute = false
			continue
		}
		if attribute {
			continue
		}
		if t.Kind == token.KindEOF || directive[t.Line] || t.Line >= len(starts) {
			continue
		}
		at, col := starts[t.Line], 0
		for _, r := range src[at:] {
			if col >= t.Character {
				break
			}
			col += token.UTF16Width(r)
			at += len(string(r))
		}
		if strings.HasPrefix(src[at:], t.Text) {
			out = append(out, Span{at, at + len(t.Text), t})
		}
	}
	return out
}
