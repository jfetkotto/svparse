package sema_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/elab"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

func specModel(t *testing.T, src string) (*sema.Compilation, *sema.Model, *ast.File) {
	t.Helper()
	toks, _ := preprocessor.Preprocess("a.sv", src, nil)
	f, errs := parser.Parse("a.sv", toks)
	if len(errs) != 0 {
		t.Fatalf("%s\n%v", src, errs)
	}
	c := sema.NewCompilation(sema.Options{SingleUnit: true})
	c.AddFile(f)
	return c, c.Model(), f
}

// ask is what an editor asks for at every name of f.
func ask(m *sema.Model, f *ast.File) {
	for _, d := range f.Decls {
		s, ok := m.ScopeOf(d)
		if !ok {
			continue
		}
		for _, sym := range s.Symbols() {
			m.TypeOf(sym)
			if sym.Kind == sema.SymParameter {
				m.ParamValue(sym, nil)
			}
		}
		ast.Inspect(d, func(n ast.Node) bool {
			if e, ok := n.(ast.Expr); ok {
				m.Query(s, e)
			}
			return true
		})
	}
}

// An editor asks about one file again and again. A type without end is worked
// out up to a limit once for the model, and given up at once from then on, by a
// query and by a pass over the design. The members worked out are counted, so
// that the test does not depend on the machine.
func TestEndlessTypeIsWorkedOutOnce(t *testing.T) {
	const use = ` endclass module m; C#(20)::A x; C#(20) h; assign x = h.v; localparam int N = $bits(C#(20)::A); endmodule`
	for name, class := range map[string]string{
		"constant function":     `class C #(int i = 0); static function int f(); if (i < 8) return 1; return $bits(C#(i+1)::A) + 1; endfunction localparam int F = f(); typedef logic [F-1:0] A; A v;`,
		"in a loop":             `class C #(int i = 0); static function int f(); int s; s = 0; for (int k = 0; k < 9; k++) s += $bits(C#(i+1)::A); return s; endfunction typedef logic [f():0] A; A v;`,
		"default of a type":     `class C #(int i = 0, type T = C#(i+1)::A); typedef int A; A v;`,
		"default of a value":    `class C #(int i = 0, int j = $bits(C#(i+1)::A)); typedef logic [j:0] A; A v;`,
		"through another class": `typedef class D; class C #(int i = 0); static function int f(); return $bits(D#(i)::B); endfunction typedef logic [f():0] A; A v; endclass class D #(int i = 0); typedef C#(i+1)::A B;`,
	} {
		t.Run(name, func(t *testing.T) {
			c, m, f := specModel(t, class+use)
			ask(m, f)
			once := m.SpecSteps()
			if once < 1000 {
				t.Fatalf("%d steps do not reach a limit", once)
			}
			const times = 100
			for range times {
				ask(m, f)
			}
			// What has an answer is worked out again at some uses, a step or two.
			if again := m.SpecSteps() - once; again > 20*times {
				t.Errorf("first %d steps, %d times more %d", once, times, again)
			}
			pass := func() int64 {
				before := m.SpecSteps()
				elab.Elaborate(context.Background(), c, elab.Options{CheckAssignments: true})
				return m.SpecSteps() - before
			}
			pass()
			if again := pass(); again > 100 {
				t.Errorf("a second pass takes %d steps", again)
			}
		})
	}
}

// A size asked for in a loop is worked out once.
func TestLoopWorksOutATypeOnce(t *testing.T) {
	steps := func(n int) int64 {
		_, m, f := specModel(t, fmt.Sprintf(`class W #(int w = 1); typedef logic [w-1:0] A; endclass class P #(int n = 1); static function int f(); int s; s = 0; for (int k = 0; k < n; k++) s += $bits(W#(8)::A); return s; endfunction localparam int F = f(); endclass module m; localparam int X = P#(%d)::F; endmodule`, n))
		ask(m, f)
		return m.SpecSteps()
	}
	if few, many := steps(2), steps(5000); few != many || few == 0 {
		t.Errorf("%d steps for a loop of 2, %d for one of 5000", few, many)
	}
}
