package sema

import (
	"fmt"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// BenchmarkQueryCall asks the type of a call again and again, as hover
// requests on one line do, from one goroutine and from several at once. The
// answer is in the cache after the first ask, so what is measured is what a
// repeated ask costs, and how much the asks hold each other up.
func BenchmarkQueryCall(b *testing.B) {
	src := `module m;
  typedef logic [7:0] byte_t;
  function automatic byte_t f(input byte_t a, input int b, input logic [3:0] c);
    return a + b + c;
  endfunction
  byte_t x; int y; logic [3:0] z; byte_t r;
  assign r = f(x, y, z);
endmodule
`
	m, c := modelB(b, src)
	d, _ := c.Lookup("m")
	s, _ := m.DefinitionScope(d)
	var call ast.Expr
	ast.Inspect(d.Decl, func(n ast.Node) bool {
		if cl, ok := n.(*ast.Call); ok {
			call = cl
		}
		return call == nil
	})
	if call == nil {
		b.Fatal("no call")
	}
	if be, ds := m.Query(s, call); len(ds) != 0 || be.Type().String() != "byte_t" {
		b.Fatalf("%v %v", be.Type(), ds)
	}
	b.Run("serial", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			m.Query(s, call)
		}
	})
	b.Run("parallel", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				m.Query(s, call)
			}
		})
	})
}

func modelB(b *testing.B, src string) (*Model, *Compilation) {
	b.Helper()
	c := NewCompilation(Options{})
	toks, _ := preprocessor.Preprocess("t.sv", src, nil)
	f, errs := parser.Parse("t.sv", toks)
	if len(errs) != 0 {
		b.Fatal(errs)
	}
	c.AddFile(f)
	return c.Model(), c
}

// A subroutine's return and formal types are kept once worked out (see
// signatureType), unless working them out raised a diagnostic or depended on
// a resolution in progress. Asking about a call again, or after asking about
// another, must give the same type and the same diagnostics as the first
// time.
func TestSignatureTypesAnswerAlike(t *testing.T) {
	src := `module m;
  typedef logic [7:0] byte_t;
  function automatic int width(int n); return n; endfunction
  function automatic byte_t f(input byte_t a, input logic [width(3):0] b);
    return a + b;
  endfunction
  function automatic nope_t g(input nope_t a); return a; endfunction
  function automatic logic [loop(1):0] loop(int n); return n; endfunction
  function automatic logic [h(1):0] h(input logic [h(2):0] a); return a; endfunction
  byte_t x; logic [3:0] y; byte_t r;
  assign r = f(x, y);
  assign r = g(x);
  assign r = loop(2);
  assign r = h(y);
endmodule
`
	toks, _ := preprocessor.Preprocess("t.sv", src, nil)
	file, errs := parser.Parse("t.sv", toks)
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	c := NewCompilation(Options{})
	c.AddFile(file)
	m := c.Model()
	d, _ := c.Lookup("m")
	s, _ := m.DefinitionScope(d)
	var calls []ast.Expr
	ast.Inspect(d.Decl, func(n ast.Node) bool {
		if a, ok := n.(*ast.ContinuousAssign); ok {
			for _, as := range a.Assigns {
				calls = append(calls, as.RHS)
			}
		}
		return true
	})
	if len(calls) != 4 {
		t.Fatalf("%d calls", len(calls))
	}
	answer := func(e ast.Expr) string {
		be, ds := m.Query(s, e)
		return fmt.Sprint(be.Type(), ds)
	}
	var first []string
	for _, e := range calls {
		first = append(first, answer(e))
	}
	for round := range 2 {
		for i := len(calls) - 1; i >= 0; i-- {
			if got := answer(calls[i]); got != first[i] {
				t.Errorf("round %d, call %d: %s, first %s", round, i, got, first[i])
			}
		}
	}
}
