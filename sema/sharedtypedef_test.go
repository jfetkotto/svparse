package sema

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

type oneHeader string

func (h oneHeader) Resolve(_, _ string) (string, string, error) { return string(h), "h.svh", nil }

// A header included by two separately compiled files declares its struct in
// each unit, at the same position: two types (LRM 3.12.1, 6.22), whichever
// unit resolves first. In one unit, the declarators of one struct share it.
func TestHeaderTypesPerUnit(t *testing.T) {
	h := oneHeader("typedef enum logic [1:0] {A, B} e_t;\ntypedef struct packed { e_t k; logic [3:0] a; } s_t;\n")
	c := NewCompilation(Options{})
	for _, f := range []struct{ path, src string }{
		{"a.sv", "`include \"h.svh\"\nmodule ma; s_t x, y; endmodule\n"},
		{"b.sv", "`include \"h.svh\"\nmodule mb; s_t x; endmodule\n"},
	} {
		toks, _ := preprocessor.Preprocess(f.path, f.src, h)
		pf, errs := parser.Parse(f.path, toks)
		if len(errs) != 0 {
			t.Fatal(errs)
		}
		c.AddFile(pf)
	}
	m := c.Model()
	typeOf := func(mod, name string, env *Env) Type {
		sc := defScope(t, m, c, mod)
		be, ds := m.NewInstance(env).Bind(sc, parseExprText(t, name))
		if len(ds) != 0 {
			t.Fatal(ds)
		}
		return be.Type()
	}
	ax, ay, bx := typeOf("ma", "x", nil), typeOf("ma", "y", nil), typeOf("mb", "x", nil)
	if !Matches(ax, ay) {
		t.Errorf("x and y of one unit: %s and %s do not match", ax, ay)
	}
	if Matches(ax, bx) {
		t.Errorf("s_t of two units match: one type for two declarations")
	}
	// An instance's environment resolves the unit's typedef in the model's
	// cache: the same type as with no environment.
	if got := typeOf("ma", "x", &Env{}); Resolve(got) != Resolve(ax) {
		t.Errorf("an instance resolved its own copy of the unit's typedef")
	}
}

// A package typedef is one type whatever environment names it.
func TestPackageTypedefShared(t *testing.T) {
	m, c := model(t, `package p; typedef struct packed { logic [7:0] d; } cfg_t; endpackage
module top #(parameter int W = 2); import p::*; cfg_t c; logic [W-1:0] w; endmodule`)
	sc := defScope(t, m, c, "top")
	w := sc.Lookup("W").Symbol
	var types []Type
	for _, env := range []*Env{nil, {Params: map[*Symbol]Const{w: mustEval(t, m, sc, "5")}}, {Params: map[*Symbol]Const{w: mustEval(t, m, sc, "7")}}} {
		be, ds := m.NewInstance(env).Bind(sc, parseExprText(t, "c"))
		if len(ds) != 0 {
			t.Fatal(ds)
		}
		types = append(types, Resolve(be.Type()))
	}
	if types[0] != types[1] || types[1] != types[2] {
		t.Errorf("cfg_t resolved apart per environment: %p %p %p", types[0], types[1], types[2])
	}
}
