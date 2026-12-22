package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
)

// checkedModel builds src and returns the model with the codes of what the
// statement and name checks report.
func checkedModel(t *testing.T, src string) (*Model, string) {
	t.Helper()
	c := NewCompilation(Options{})
	c.AddFile(parseFile(t, "t.sv", src))
	m := c.Model()
	return m, codes(m.CheckStatements()) + codes(m.CheckNames())
}

// bitsOfVar is the width of the type of the only variable named name in the
// model, -1 if there is none or its width is not known.
func bitsOfVar(t *testing.T, m *Model, name string) int {
	t.Helper()
	var scopes []*Scope
	for _, s := range m.nodes {
		scopes = append(scopes, s)
	}
	for _, s := range m.units {
		scopes = append(scopes, s)
	}
	for _, s := range scopes {
		if sym, ok := s.Own(name); ok && sym.Kind == SymVariable {
			ty, _ := m.TypeOf(sym)
			if w, ok := Bits(ty); ok {
				return w
			}
			return -1
		}
	}
	return -1
}

// A typedef's right-hand side, and its dimensions, are above its name: a
// name there of the type being declared is the type of that name in an
// enclosing scope, in every kind of scope (LRM 26.3, 6.18): one the
// compilation unit declares, or imports with a wildcard, or a module imports
// around a scope nested in it. A package is left out: it may not refer to the
// unit's items (LRM 26.2, see TestTypedefOfSameNameAfterImportOrInPackage).
func TestTypedefOfSameNameNamesOuterType(t *testing.T) {
	scopes := []struct{ name, open, close string }{
		{"module", "module m;", "endmodule"},
		{"class", "class K;", "endclass module m; K k; initial k = new; endmodule"},
		{"interface", "interface i;", "endinterface module m; i u (); endmodule"},
		{"program", "program g;", "endprogram"},
		{"generate block", "module m; if (1) begin : g", "end endmodule"},
		{"function", "module m; function automatic void f();", "endfunction endmodule"},
		{"task", "module m; task automatic t();", "endtask endmodule"},
		{"named block", "module m; initial begin : b", "end endmodule"},
		{"nested module", "module o; module n;", "endmodule n u (); endmodule"},
	}
	outers := []string{
		"typedef int a_t;",
		"package q; typedef int a_t; endpackage import q::*;",
	}
	forms := []struct {
		typedef string
		bits    int
	}{
		{"typedef a_t a_t;", 32},
		{"typedef a_t a_t [2];", 64},
		{"typedef a_t a_t [$bits(a_t)];", 1024},
	}
	check := func(src string, bits int) {
		t.Helper()
		m, got := checkedModel(t, src)
		if got != "" {
			t.Errorf("%s\ngot %q", src, got)
		}
		if w := bitsOfVar(t, m, "x"); w != bits {
			t.Errorf("%s\nx has %d bits, want %d", src, w, bits)
		}
	}
	for _, f := range forms {
		for _, o := range outers {
			for _, sc := range scopes {
				check(o+" "+sc.open+" "+f.typedef+" a_t x; "+sc.close, f.bits)
			}
		}
		for _, sc := range scopes[4:8] {
			src := "package q; typedef int a_t; endpackage " + strings.Replace(sc.open, "module m;", "module m; import q::*;", 1) + " " + f.typedef + " a_t x; " + sc.close
			check(src, f.bits)
		}
	}
}

// The width of the local type, the outer int's, is known to a parameter.
func TestTypedefOfSameNameHasTheOuterWidth(t *testing.T) {
	src := "typedef int a_t; module m; if (1) begin : g typedef a_t a_t; a_t x; localparam int W = $bits(a_t); end endmodule"
	m, got := checkedModel(t, src)
	if got != "" {
		t.Fatalf("got %q", got)
	}
	found := false
	for _, s := range m.nodes {
		if sym, ok := s.Own("W"); ok {
			found = true
			if v, ds := m.ParamValue(sym, nil); len(ds) != 0 {
				t.Errorf("W: %v", ds)
			} else if n, ok := v.Int64(); !ok || n != 32 {
				t.Errorf("W = %v, want 32", v)
			}
		}
	}
	if !found {
		t.Fatal("no W")
	}
}

// A type name above a typedef of the same name in the same scope, in a
// declaration or a parameter's default, names the outer type (LRM 26.3).
func TestTypeUsedAboveLocalTypedefNamesOuterType(t *testing.T) {
	for _, tc := range []struct {
		src  string
		bits int
	}{
		{"typedef int c_t; module m; c_t x; typedef byte c_t; c_t y; endmodule", 32},
		{"typedef int c_t; module m; localparam type T = c_t; typedef byte c_t; T x; c_t y; endmodule", 32},
		{"typedef int c_t; module m; localparam int W = $bits(c_t); typedef byte c_t; logic [W-1:0] x; c_t y; endmodule", 32},
		{"typedef int c_t; module m; if (1) begin : g localparam type T = c_t; typedef byte c_t; T x; c_t y; end endmodule", 32},
		{"typedef int c_t; interface i; localparam type T = c_t; typedef byte c_t; T x; c_t y; endinterface module m; i u (); endmodule", 32},
		{"typedef int c_t; class K; c_t x; typedef byte c_t; c_t y; endclass module m; K k; endmodule", 32},
		{"typedef int c_t; module m; function automatic void f(); c_t x; endfunction typedef byte c_t; c_t y; endmodule", 32},
		{"typedef int a_t; class K; typedef a_t b_t; typedef b_t a_t; a_t x; endclass module m; K k; endmodule", 32},
		{"typedef int a_t; module m; typedef a_t b_t; typedef b_t a_t; a_t x; endmodule", 32},
		{"typedef int a_t; module m; typedef enum a_t { A, B } a_t; a_t x; endmodule", 32},
		{"package q; typedef int a_t; endpackage module m; import q::*; function automatic int f(); typedef a_t a_t; a_t x = 1; return x; endfunction endmodule", 32},
	} {
		m, got := checkedModel(t, tc.src)
		if got != "" {
			t.Errorf("%s\ngot %q", tc.src, got)
		}
		if w := bitsOfVar(t, m, "x"); w != tc.bits {
			t.Errorf("%s\nx has %d bits, want %d", tc.src, w, tc.bits)
		}
	}
}

// With no declaration of the name before the reference, the typedef below is
// what it names: a use before the declaration, reported as one, or a type
// defined in terms of itself after a forward typedef (LRM 6.18).
func TestTypeWithNoOuterDeclarationIsStillReported(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"module m; typedef a_t a_t; a_t x; endmodule", "undeclared-identifier"},
		{"module m; c_t x; typedef byte c_t; endmodule", "undeclared-identifier"},
		{"module m; localparam type T = c_t; typedef byte c_t; T x; endmodule", "undeclared-identifier"},
		{"typedef int a_t; module m; typedef a_t; typedef a_t a_t; a_t x; endmodule", "invalid-type"},
		{"typedef int a_t; class K; typedef a_t; typedef a_t a_t [$]; a_t x; endclass module m; K k; endmodule", "invalid-type"},
		{"class K; typedef a_t; typedef a_t a_t; endclass module m; K k; endmodule", "invalid-type"},
		{"interface i; typedef C C; C x; endinterface module m; i u (); endmodule", "invalid-type"},
		// A member of the struct the typedef declares sees it (as slang has it).
		{"typedef int a_t; module m; typedef struct { a_t f; } a_t; a_t x; endmodule", "invalid-type"},
	} {
		if _, got := checkedModel(t, tc.src); got != tc.want {
			t.Errorf("%s\ngot %q, want %q", tc.src, got, tc.want)
		}
	}
}

// A typedef below a reference that a wildcard import supplied in its place
// declares the name again once the import made it locally visible (LRM 26.3);
// one in a package that names the compilation unit's type refers to the unit
// (LRM 26.2).
func TestTypedefOfSameNameAfterImportOrInPackage(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"package q; typedef int a_t; endpackage module m; import q::*; typedef a_t a_t; a_t v; endmodule", "duplicate-declaration"},
		{"package q; typedef int c_t; endpackage package p; import q::*; localparam type T = c_t; typedef byte c_t; T x; endpackage module m; p::T v; endmodule", "duplicate-declaration"},
		{"typedef int a_t; package p; typedef a_t a_t; a_t x; endpackage module m; p::a_t v; endmodule", "undeclared-identifier"},
		{"typedef int c_t; package p; localparam type T = c_t; typedef byte c_t; endpackage module m; p::T v; endmodule", "undeclared-identifier"},
	} {
		if _, got := checkedModel(t, tc.src); got != tc.want {
			t.Errorf("%s\ngot %q, want %q", tc.src, got, tc.want)
		}
	}
}

// A qualified type name refers to the type it qualifies, not to the typedef
// of the same name being declared (LRM 6.18, 26.3, 8.23).
func TestTypedefOfQualifiedTypeOfSameName(t *testing.T) {
	for _, tc := range []struct {
		src  string
		bits int
	}{
		{"package q; typedef int a_t; endpackage module m; typedef q::a_t a_t; a_t x; endmodule", 32},
		{"package q; typedef int a_t; endpackage package p; typedef q::a_t a_t; a_t x; endpackage module m; p::a_t y; endmodule", 32},
		{"package q; typedef int a_t; endpackage interface i; typedef q::a_t a_t; a_t x; endinterface module m; i u (); endmodule", 32},
		{"typedef int a_t; module m; typedef $unit::a_t a_t; a_t x; endmodule", 32},
		{"class K; typedef byte q_t; endclass module m; typedef K::q_t q_t; q_t x; endmodule", 8},
		{"class K #(type T = int); typedef T q_t; endclass module m; typedef K#(byte)::q_t q_t; q_t x; endmodule", 8},
		{"interface i; typedef byte n_t; endinterface module s (i p); typedef p.n_t n_t; n_t x; endmodule module m; i u (); s v (u); endmodule", -1},
	} {
		m, got := checkedModel(t, tc.src)
		if got != "" {
			t.Errorf("%s\ngot %q", tc.src, got)
		}
		if w := bitsOfVar(t, m, "x"); tc.bits > 0 && w != tc.bits {
			t.Errorf("%s\nx has %d bits, want %d", tc.src, w, tc.bits)
		}
	}
}

// In LRM 8.24's case the prototype's type is the outer one and the
// out-of-block declaration's the class's: they differ, which is an error.
// Where both see the same declaration nothing is reported.
func TestOutOfBlockArgumentNamesAnotherTypeThanPrototype(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"typedef int T; class C; extern function void f(T x); typedef real T; endclass function void C::f(T x); endfunction module m; endmodule", "class-rule"},
		{"typedef int T; class C; extern task t(int a, T x); typedef real T; endclass task C::t(int a, T x); endtask module m; endmodule", "class-rule"},
		{"typedef int T; class C; typedef real T; extern function void f(T x); endclass function void C::f(T x); endfunction module m; endmodule", ""},
		{"typedef int T; class C; extern function void f(T x); endclass function void C::f(T x); endfunction module m; endmodule", ""},
		{"class C; extern function void f(T x); typedef real T; endclass function void C::f(T x); endfunction module m; endmodule", ""},
	} {
		if _, got := checkedModel(t, tc.src); got != tc.want {
			t.Errorf("%s\ngot %q, want %q", tc.src, got, tc.want)
		}
	}
}

// LookupAt, which navigation uses for a type name, finds the outer typedef
// above the local one and the local one below it; the type resolved for the
// local typedef is the outer int.
func TestLookupAtFindsOuterTypedef(t *testing.T) {
	src := "typedef int a_t;\nclass K;\n  typedef a_t a_t;\n  a_t x;\nendclass\nmodule m; K k; endmodule"
	m, got := checkedModel(t, src)
	if got != "" {
		t.Fatalf("got %q", got)
	}
	var ks *Scope
	var td *ast.Typedef
	for n, s := range m.nodes {
		if c, ok := n.(*ast.Class); ok && c.Name == "K" {
			ks = s
			td = c.Body[0].(*ast.Typedef)
		}
	}
	if ks == nil {
		t.Fatal("no scope for K")
	}
	rhs := td.Underlying.(*ast.TypeAlias).Type
	outer := ks.LookupAt("a_t", rhs.Position).Symbol
	if outer == nil || outer.Scope.Kind != ScopeUnit {
		t.Fatalf("the right-hand side found %v, want the unit's a_t", outer)
	}
	below := ast.Position{File: "t.sv", Line: 3, Character: 2}
	if inner := ks.LookupAt("a_t", below).Symbol; inner == nil || inner.Scope != ks {
		t.Errorf("below the typedef found %v, want K's a_t", inner)
	}
	if plain := ks.Lookup("a_t").Symbol; plain == nil || plain.Scope != ks {
		t.Errorf("Lookup found %v, want K's a_t", plain)
	}
	// The right-hand side is the unit's alias, which K's a_t stands for.
	typ, ds := m.ResolveType(ks, &rhs)
	local, _ := m.ResolveType(ks, &ast.Type{Position: below, Name: "a_t"})
	if w, ok := Bits(typ); len(ds) != 0 || !ok || w != 32 {
		t.Errorf("the right-hand side resolves to %v %v, want the 32-bit a_t", typ, ds)
	}
	a, ok := local.(*Alias)
	if !ok || a.Target == nil || a.Target == local {
		t.Fatalf("K's a_t is %#v, want an alias of the unit's a_t", local)
	}
	if inner, ok := a.Target.(*Alias); !ok || inner.Name != "a_t" || Resolve(inner) != Resolve(typ) {
		t.Errorf("K's a_t stands for %#v, want the unit's a_t", a.Target)
	}
}

// A wildcard import written after a type name supplies nothing to it (LRM
// 26.3): with a typedef below, the name is used before its declaration; with
// none, before the import.
func TestImportAfterTypeNameSuppliesNothing(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"package p; typedef shortint a_t; endpackage module m; a_t z; import p::*; typedef byte a_t; endmodule", "undeclared-identifier"},
		{"package p; typedef shortint a_t; endpackage module m; a_t z; import p::*; endmodule", "undeclared-identifier"},
		{"package p; typedef shortint a_t; endpackage module m; import p::*; a_t z; endmodule", ""},
	} {
		if _, got := checkedModel(t, tc.src); got != tc.want {
			t.Errorf("%s\ngot %q, want %q", tc.src, got, tc.want)
		}
	}
	m, _ := checkedModel(t, "package p; typedef shortint a_t; endpackage module m; a_t z; import p::*; typedef byte a_t; endmodule")
	if w := bitsOfVar(t, m, "z"); w == 16 {
		t.Errorf("z has p::a_t's 16 bits; the import is after it")
	}
}

// A value of an enclosing scope that a type name above a typedef of the same
// name finds is not a type (LRM 6.18, 26.3); in "$bits", which takes an
// expression as well as a type (LRM 20.6), it is the value.
func TestOuterValueFoundForATypeName(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"int a_t; module m; a_t x; typedef byte a_t; initial $display(x); endmodule", "invalid-type"},
		{"parameter a_t = 3; module m; a_t x; typedef byte a_t; initial $display(x); endmodule", "invalid-type"},
		{"package p; int a_t; endpackage import p::*; module m; a_t x; typedef byte a_t; initial $display(x); endmodule", "invalid-type"},
		{"parameter a_t = 3; module m; a_t x; endmodule", "invalid-type"},
		{"int a_t; module m; localparam int W = $bits(a_t); typedef byte a_t; a_t y; endmodule", ""},
	} {
		if _, got := checkedModel(t, tc.src); got != tc.want {
			t.Errorf("%s\ngot %q, want %q", tc.src, got, tc.want)
		}
	}
	m, _ := checkedModel(t, "int a_t; module m; localparam int W = $bits(a_t); typedef byte a_t; a_t y; endmodule")
	for _, s := range m.nodes {
		if sym, ok := s.Own("W"); ok {
			if v, ds := m.ParamValue(sym, nil); len(ds) != 0 {
				t.Errorf("W: %v", ds)
			} else if n, ok := v.Int64(); !ok || n != 32 {
				t.Errorf("W = %v, want 32", v)
			}
		}
	}
}

// An out-of-block argument type written with the class qualifier names the
// class's type, which is not the outer one the prototype names (LRM 8.24).
func TestQualifiedOutOfBlockArgumentNamesAnotherType(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"typedef int T; class C; extern function void f(T x); typedef real T; endclass function void C::f(C::T x); endfunction module m; endmodule", "class-rule"},
		{"typedef int T; class C; typedef real T; extern function void f(T x); endclass function void C::f(C::T x); endfunction module m; endmodule", ""},
		{"package p; typedef int T; endpackage import p::*; class C; extern function void f(T x); endclass function void C::f(p::T x); endfunction module m; endmodule", ""},
		{"package p; typedef int T; endpackage typedef int T; class C; extern function void f(T x); endclass function void C::f(p::T x); endfunction module m; endmodule", "class-rule"},
	} {
		if _, got := checkedModel(t, tc.src); got != tc.want {
			t.Errorf("%s\ngot %q, want %q", tc.src, got, tc.want)
		}
	}
}

// A class that declares a name replaces the member of that name it would
// inherit (LRM 8.15, 23.9), so a reference above the class's own declaration
// sees neither and finds the name further out (LRM 26.3); slang reads it so.
// With nothing further out the class's own typedef is what it names.
func TestReferenceAboveOwnTypedefSkipsInheritedMember(t *testing.T) {
	param := func(m *Model, name string) int64 {
		t.Helper()
		for _, s := range m.nodes {
			if sym, ok := s.Own(name); ok && sym.Kind == SymParameter {
				v, ds := m.ParamValue(sym, nil)
				if n, ok := v.Int64(); ok && len(ds) == 0 {
					return n
				}
			}
		}
		return -1
	}
	for _, tc := range []struct {
		src  string
		want int64
	}{
		// The outer int, not B's shortint.
		{"typedef int a_t; class B; typedef shortint a_t; endclass class D extends B; localparam int W = $bits(a_t); typedef byte a_t; endclass module m; endmodule", 32},
		{"typedef int a_t; class A; typedef shortint a_t; endclass class B extends A; endclass class D extends B; a_t v; localparam int W = $bits(v); typedef byte a_t; endclass module m; endmodule", 32},
		{"typedef int a_t; class B; typedef shortint a_t; endclass class K extends B; typedef a_t a_t; localparam int W = $bits(a_t); endclass module m; endmodule", 32},
		{"typedef int a_t; class B #(type T = int); typedef T a_t; endclass class D extends B#(shortint); localparam int W = $bits(a_t); typedef byte a_t; endclass module m; endmodule", 32},
		{"typedef int a_t; class B; typedef shortint a_t; endclass class O extends B; class N; localparam int W = $bits(a_t); endclass typedef byte a_t; endclass module m; endmodule", 32},
		// Controls: no redeclaration inherits; a forward typedef above selects
		// the class's own type; a qualified name is the base's.
		{"class B; typedef shortint a_t; endclass class D extends B; localparam int W = $bits(a_t); endclass module m; endmodule", 16},
		{"class B; typedef shortint a_t; endclass class D extends B; typedef a_t; localparam int W = $bits(a_t); typedef byte a_t; endclass module m; endmodule", 8},
		{"typedef int a_t; class B; typedef shortint a_t; endclass class D extends B; localparam int W = $bits(B::a_t); typedef byte a_t; endclass module m; endmodule", 16},
		// Nothing further out: the class's own typedef, as before.
		{"class B; typedef shortint a_t; endclass class D extends B; localparam int W = $bits(a_t); typedef byte a_t; endclass module m; endmodule", 8},
	} {
		m, got := checkedModel(t, tc.src)
		if got != "" {
			t.Errorf("%s\ngot %q", tc.src, got)
		}
		if w := param(m, "W"); w != tc.want {
			t.Errorf("%s\nW = %d, want %d", tc.src, w, tc.want)
		}
	}
	src := "class B; typedef int a_t; endclass class K extends B; typedef a_t a_t; a_t x; endclass module m; K k; endmodule"
	if _, got := checkedModel(t, src); got != "invalid-type" {
		t.Errorf("%s\ngot %q, want invalid-type", src, got)
	}
}

// A reference written outside a scope it is resolved in, as a bind's actuals
// are in its target (LRM 23.11), sees all the scope declares: the order of
// declarations counts only within the text of the scope (LRM 26.3).
func TestLookupAtOutsideTheScopeSeesAllOfIt(t *testing.T) {
	src := "typedef shortint a_t;\nmodule tgt;\n  typedef int a_t;\nendmodule\n"
	m, got := checkedModel(t, src)
	if got != "" {
		t.Fatalf("got %q", got)
	}
	var ts *Scope
	for n, s := range m.nodes {
		if c, ok := n.(*ast.Container); ok && c.Name == "tgt" {
			ts = s
		}
	}
	if ts == nil {
		t.Fatal("no scope for tgt")
	}
	above := ast.Position{File: "t.sv", Line: 0, Character: 2}
	if sym := ts.LookupAt("a_t", above).Symbol; sym == nil || sym.Scope != ts {
		t.Errorf("a reference above tgt found %v, want tgt's a_t", sym)
	}
	inside := ast.Position{File: "t.sv", Line: 1, Character: 12}
	if sym := ts.LookupAt("a_t", inside).Symbol; sym == nil || sym.Scope.Kind != ScopeUnit {
		t.Errorf("a reference in tgt above its typedef found %v, want the unit's a_t", sym)
	}
}

// A wildcard import written after a reference supplies nothing to it, whether
// or not a declaration below is passed over (LRM 26.3), for a value as for a
// type; a type parameter and a class below the reference are passed over as a
// typedef is.
func TestLookupAtPassesOverLaterImportsAndTypes(t *testing.T) {
	src := "typedef shortint a_t;\nparameter int v = 7;\ntypedef int C;\npackage p; typedef int a_t; parameter int v = 5; endpackage\n" +
		"module m;\n  localparam int W = $bits(a_t) + v + $bits(C);\n  import p::*;\n  localparam type b_t = byte;\n  class C; endclass\nendmodule\n"
	m, _ := checkedModel(t, src)
	var ms *Scope
	for n, s := range m.nodes {
		if c, ok := n.(*ast.Container); ok && c.Name == "m" {
			ms = s
		}
	}
	if ms == nil {
		t.Fatal("no scope for m")
	}
	use := ast.Position{File: "t.sv", Line: 5, Character: 20}
	for _, name := range []string{"a_t", "v", "C"} {
		if r := ms.LookupAt(name, use); r.Symbol == nil || r.Symbol.Scope.Kind != ScopeUnit || r.Via != "" {
			t.Errorf("%s above the import and the class found %+v, want the unit's", name, r)
		}
	}
	below := ast.Position{File: "t.sv", Line: 9, Character: 0}
	if r := ms.LookupAt("a_t", below); r.Via != "p" {
		t.Errorf("a_t below the import found %+v, want p's", r)
	}
	if r := ms.LookupAt("C", below); r.Symbol == nil || r.Symbol.Scope != ms {
		t.Errorf("C below the class found %+v, want m's", r)
	}
}

// A forward typedef declares its name from where it is written (LRM 6.18), so
// a use between "typedef class B;" and the class finds the class, not a B
// further out: in a package that imports one, beside one in $unit, in a module
// and in a generate block. A use above the forward typedef still goes outward.
func TestForwardTypedefDeclaresClassFromThere(t *testing.T) {
	for _, src := range []string{
		"package p; class B; int k; endclass endpackage package q; import p::*; typedef class B; class A; B b; function int f(); return b.j; endfunction endclass class B; int j; endclass endpackage module top; q::A a = new; endmodule",
		"class B; int k; endclass package q; typedef class B; class A; B b; function int f(); return b.j; endfunction endclass class B; int j; endclass endpackage module top; q::A a = new; endmodule",
		"class B; int k; endclass module top; typedef class B; class A; B b; function int f(); return b.j; endfunction endclass class B; int j; endclass A a = new; endmodule",
		"class B; int k; endclass module top; if (1) begin : g typedef class B; class A; B b; function int f(); return b.j; endfunction endclass class B; int j; endclass A a = new; end endmodule",
		"class B; int k; endclass module top; class A; B b; function int f(); return b.k; endfunction endclass typedef class B; class B; int j; endclass A a = new; endmodule",
	} {
		if _, got := checkedModel(t, src); got != "" {
			t.Errorf("%s\ngot %q", src, got)
		}
	}
	src := "class B; int k; endclass\nmodule m;\n  typedef class B;\n  B b;\n  class B; int j; endclass\nendmodule\n"
	m, _ := checkedModel(t, src)
	var ms *Scope
	for n, s := range m.nodes {
		if c, ok := n.(*ast.Container); ok && c.Name == "m" {
			ms = s
		}
	}
	if ms == nil {
		t.Fatal("no scope for m")
	}
	if r := ms.LookupAt("B", ast.Position{File: "t.sv", Line: 3, Character: 2}); r.Symbol == nil || r.Symbol.Scope != ms {
		t.Errorf("B after the forward typedef found %+v, want m's class", r)
	}
	if r := ms.LookupAt("B", ast.Position{File: "t.sv", Line: 2, Character: 0}); r.Symbol == nil || r.Symbol.Scope.Kind != ScopeUnit {
		t.Errorf("B above the forward typedef found %+v, want the unit's class", r)
	}
}

// LookupQualifiedAt orders the first qualifier as LookupAt orders a name (LRM
// 26.3), and the name checks report nothing for a qualified name that finds
// the outer one. Written outside the scope it is resolved in, as an
// out-of-block body is, a qualified name sees all of that scope.
func TestLookupQualifiedAtOrdersTheFirstQualifier(t *testing.T) {
	src := "class C1; typedef int T; endclass\nclass C2; typedef byte T; endclass\ntypedef C1 a_t;\n" +
		"class K;\n  localparam int W = $bits(a_t::T);\n  extern static function int f();\n  typedef C2 a_t;\nendclass\n" +
		"function int K::f(); return $bits(a_t::T); endfunction\nmodule m; endmodule\n"
	m, got := checkedModel(t, src)
	if got != "" {
		t.Fatalf("got %q", got)
	}
	var ks, fs *Scope
	for n, s := range m.nodes {
		switch x := n.(type) {
		case *ast.Class:
			if x.Name == "K" {
				ks = s
			}
		case *ast.Function:
			if x.Scope != "" {
				fs = s
			}
		}
	}
	if ks == nil || fs == nil {
		t.Fatal("no scope for K or K::f")
	}
	path := []string{"a_t", "T"}
	owner := func(r Result) string {
		if r.Symbol == nil || r.Symbol.Scope == nil {
			return ""
		}
		return r.Symbol.Scope.Name
	}
	if o := owner(ks.LookupQualifiedAt(path, ast.Position{File: "t.sv", Line: 4, Character: 26})); o != "C1" {
		t.Errorf("a_t::T above K's a_t is %s's T, want C1's", o)
	}
	if o := owner(ks.LookupQualifiedAt(path, ast.Position{File: "t.sv", Line: 7, Character: 0})); o != "C2" {
		t.Errorf("a_t::T below K's a_t is %s's T, want C2's", o)
	}
	if o := owner(fs.LookupQualifiedAt(path, ast.Position{File: "t.sv", Line: 8, Character: 35})); o != "C2" {
		t.Errorf("a_t::T in the out-of-block body is %s's T, want C2's", o)
	}
	if o := owner(ks.LookupQualified(path)); o != "C2" {
		t.Errorf("LookupQualified found %s's T, want C2's", o)
	}
}
