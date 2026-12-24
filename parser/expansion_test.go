package parser

import (
	"slices"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
)

// A node from a macro body keeps the body's position and says which use of
// the macro it came from, following nested uses out (LRM 22.5.1).
func TestExpansionPositions(t *testing.T) {
	src := "`define DECL(n) logic n;\n" +
		"`define TWO logic c; `DECL(d)\n" +
		"module m;\n" +
		"  `DECL(a)\n" +
		"  `DECL(b)\n" +
		"  `TWO\n" +
		"  logic e;\n" +
		"endmodule\n"
	f, errs := parseSrc(t, src)
	if len(errs) != 0 {
		t.Fatalf("errors: %v", errs)
	}
	got := map[string]ast.Position{}
	ast.Inspect(f, func(n ast.Node) bool {
		if v, ok := n.(*ast.Variable); ok {
			got[v.Name] = v.Position
		}
		return true
	})
	// The names are arguments, written at the use: not expanded, except d,
	// written in TWO's body.
	if d := got["d"]; d.Expansion == nil || d.Expansion.Macro != "TWO" {
		t.Errorf("d: Expansion %+v, want TWO's", d.Expansion)
	}
	for _, name := range []string{"a", "b", "e"} {
		if got[name].Expansion != nil {
			t.Errorf("%s: Expansion %+v, want nil", name, got[name].Expansion)
		}
	}
	// "logic c" is in TWO's body, used on line 5 (0-based).
	c := got["c"]
	if c.Line != 1 || c.Expansion == nil || c.Expansion.Macro != "TWO" || c.Expansion.Use.Line != 5 || c.Expansion.Use.Character != 2 {
		t.Fatalf("c: %+v (expansion %+v)", c, c.Expansion)
	}
	if out := c.Outermost(); out.Line != 5 || out.Character != 2 || out.EndCharacter != 6 || out.Expansion != nil {
		t.Errorf("c outermost: %+v", out)
	}
	if p := (ast.Position{Line: 3}); p.Outermost() != p {
		t.Errorf("Outermost of a written position changed it")
	}
}

// Every node from one macro use shares one Expansion; another use gets its
// own, and a use nested in another macro's body points at the outer one.
func TestExpansionSharing(t *testing.T) {
	src := "`define PAIR logic x1; logic x2;\n" +
		"`define WRAP `PAIR\n" +
		"module m;\n" +
		"  `PAIR\n" +
		"  `WRAP\n" +
		"endmodule\n"
	f, errs := parseSrc(t, src)
	if len(errs) != 0 {
		t.Fatalf("errors: %v", errs)
	}
	var vars []ast.Position
	ast.Inspect(f, func(n ast.Node) bool {
		if v, ok := n.(*ast.Variable); ok {
			vars = append(vars, v.Position)
		}
		return true
	})
	if len(vars) != 4 {
		t.Fatalf("got %d variables", len(vars))
	}
	if vars[0].Expansion == nil || vars[0].Expansion != vars[1].Expansion {
		t.Errorf("one use, two Expansions: %p %p", vars[0].Expansion, vars[1].Expansion)
	}
	if vars[0].Expansion == vars[2].Expansion {
		t.Errorf("two uses share an Expansion")
	}
	inner := vars[2].Expansion
	if inner == nil || inner.Macro != "PAIR" || inner.Use.Line != 1 || inner.Use.Expansion == nil || inner.Use.Expansion.Macro != "WRAP" {
		t.Fatalf("nested: %+v", inner)
	}
	if out := vars[2].Outermost(); out.Line != 4 || out.Character != 2 {
		t.Errorf("nested outermost: %+v", out)
	}
}

// TestFileJoined: the names a macro made of several pieces are listed with the
// place a declaration of the name has, which stays the first piece's, so a
// consumer can tell them from names that stand in the source (LRM 22.5.1).
func TestFileJoined(t *testing.T) {
	src := "`define REG(n) logic n; logic n``_q; logic x_``n;\n" +
		"`define P foo\n" +
		"`define ESC(n) logic \\i_``n ;\n" +
		"module m;\n" +
		"  /* \U0001D11E */ `REG(foo)\n" +
		"  `ESC(`P)\n" +
		"  assign foo_q = foo;\n" +
		"endmodule\n"
	f, errs := parseSrc(t, src)
	if len(errs) != 0 {
		t.Fatalf("errors: %v", errs)
	}
	at := map[string]ast.Position{}
	ast.Inspect(f, func(n ast.Node) bool {
		if v, ok := n.(*ast.Variable); ok {
			at[v.Name] = v.Position
		}
		return true
	})
	var names []string
	for _, j := range f.Joined {
		names = append(names, j.Name)
		if j.Position != at[j.Name] {
			t.Errorf("%s: joined at %+v, declared at %+v", j.Name, j.Position, at[j.Name])
		}
	}
	if want := []string{"foo_q", "x_foo", `\i_foo`}; !slices.Equal(names, want) {
		t.Fatalf("joined %q, want %q", names, want)
	}
	if p := at["foo_q"]; p.Line != 4 || p.Character != 16 || p.Expansion != nil || p.Line != at["foo"].Line || p.Character != at["foo"].Character {
		t.Errorf("foo_q is at %+v, want the place of foo, %+v", p, at["foo"])
	}
}
