package preprocessor

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/token"
)

// A file that makes many more tokens than it holds (here through a macro) is
// put out in chunks and joined in order.
func TestOutputSpansChunks(t *testing.T) {
	var b strings.Builder
	// Each use is four tokens in the file and twelve out of it.
	b.WriteString("`define ROW(n) n , n , n , n , n , n ,\n")
	const rows = 3*outChunk + 17
	for i := range rows {
		fmt.Fprintf(&b, "`ROW(%d)", i)
	}
	toks, errs := Preprocess("c.sv", b.String(), nil)
	if len(errs) != 0 {
		t.Fatalf("errors: %v", errs[0])
	}
	var got []Token
	for _, tok := range toks {
		if tok.Text != "" {
			got = append(got, tok)
		}
	}
	if len(got) != 12*rows {
		t.Fatalf("got %d tokens, want %d", len(got), 12*rows)
	}
	for i := range 6 * rows {
		if got[2*i].Text != fmt.Sprint(i/6) || got[2*i+1].Text != "," {
			t.Fatalf("token %d is %q %q", 2*i, got[2*i].Text, got[2*i+1].Text)
		}
	}
}

// last sees the token put last, also when it ended the chunk before.
func TestOutputLastAcrossChunks(t *testing.T) {
	p := &preprocessor{out: make([]Token, 0, 2)}
	if _, ok := p.last(); ok {
		t.Fatal("last of nothing put")
	}
	for _, s := range []string{"a", "extern"} {
		p.put(Token{Token: tokenText(s)})
	}
	if l, _ := p.last(); l.Text != "extern" || len(p.done) != 0 {
		t.Fatalf("last %q, %d chunks done", l.Text, len(p.done))
	}
	p.put(Token{Token: tokenText("module")})
	if len(p.done) != 1 || len(p.out) != 1 {
		t.Fatalf("%d chunks done, %d in the current one", len(p.done), len(p.out))
	}
	p.out = p.out[:0]
	if l, _ := p.last(); l.Text != "extern" {
		t.Fatalf("last %q across the chunk boundary", l.Text)
	}
}

func tokenText(s string) token.Token { return token.Token{Text: s} }
