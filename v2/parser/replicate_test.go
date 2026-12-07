package parser

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
)

// A pattern replication and a multiple concatenation used as a pattern item
// print back as written, and parse to different nodes (LRM 10.9.1, 11.4.12.1).
func TestReplicateRoundTrip(t *testing.T) {
	for src, pattern := range map[string]bool{"'{2 {1}}": true, "'{{4 {1'b1}}}": false} {
		e, errs := parseExprSrc(src)
		if len(errs) != 0 {
			t.Fatalf("%s: %v", src, errs)
		}
		p, ok := e.(*ast.AssignPattern)
		if !ok || len(p.Items) != 1 {
			t.Fatalf("%s parsed as %T", src, e)
		}
		if r, ok := p.Items[0].(*ast.Replicate); !ok || r.Pattern != pattern {
			t.Errorf("%s: item %#v", src, p.Items[0])
		}
		if got := ast.ExprString(e); got != src {
			t.Errorf("ExprString = %q, want %q", got, src)
		}
	}
}
