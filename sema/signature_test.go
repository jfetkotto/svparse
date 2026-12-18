package sema

import (
	"fmt"
	"strings"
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

// Whether a subroutine's signature type is reported must not depend on what
// was asked before: a Query (which reports no LRM 8.25 specialisation error)
// must not leave a type behind that a later Bind reads without reporting.
func TestSignatureTypesKeepNoQuietAnswer(t *testing.T) {
	for _, src := range []string{
		`class C #(int P = 1); endclass
module m; function automatic C #(1,2) f(); return null; endfunction initial $display(f()); endmodule`,
		`class C #(int P = 1); endclass
module m; function automatic int f(C #(1,2) h); return 0; endfunction int x; initial x = f(null); endmodule`,
	} {
		toks, _ := preprocessor.Preprocess("t.sv", src, nil)
		file, errs := parser.Parse("t.sv", toks)
		if len(errs) != 0 {
			t.Fatal(errs)
		}
		ask := func(queryFirst bool, instance bool) string {
			c := NewCompilation(Options{})
			c.AddFile(file)
			m := c.Model()
			d, _ := c.Lookup("m")
			s, _ := m.DefinitionScope(d)
			var call ast.Expr
			ast.Inspect(d.Decl, func(n ast.Node) bool {
				if cl, ok := n.(*ast.Call); ok && call == nil {
					if id, ok := cl.Func.(*ast.Ident); ok && id.Name == "f" {
						call = cl
					}
				}
				return call == nil
			})
			if call == nil {
				t.Fatal("no call")
			}
			if instance {
				in := m.NewInstance(nil)
				if queryFirst {
					in.Query(s, call)
				}
				_, ds := in.Bind(s, call)
				return fmt.Sprint(ds)
			}
			if queryFirst {
				m.Query(s, call)
			}
			_, ds := m.Bind(s, call)
			return fmt.Sprint(ds)
		}
		for _, instance := range []bool{false, true} {
			alone, after := ask(false, instance), ask(true, instance)
			if alone != after {
				t.Errorf("instance %v: %s\nBind alone: %s\nafter Query: %s", instance, src, alone, after)
			}
			if !strings.Contains(alone, "8.25") {
				t.Errorf("instance %v: %s\nno LRM 8.25 report: %s", instance, src, alone)
			}
		}
	}
}
