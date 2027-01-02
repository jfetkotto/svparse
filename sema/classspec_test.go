package sema

import (
	"slices"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/svint"
)

// Specializations of a parameterized class are distinct types (LRM 8.25), a
// typed mailbox carries one type (15.4), and a type declared in a design
// element is one type per instance (6.22.1).
func TestClassSpecializationRules(t *testing.T) {
	const box = "class Box #(type T = int, int N = 1); T v; endclass "
	cases := []struct {
		name, src, want string
	}{
		{"same values", "module m; " + box + "Box #(int, 1) a; Box #(int, 1) b; initial a = b; endmodule", ""},
		{"default equals explicit", "module m; " + box + "Box #() a; Box #(int, 1) b; initial a = b; endmodule", ""},
		{"member type ok", "module m; " + box + "Box #(string) b; initial b.v = \"x\"; endmodule", ""},
		{"bare scope", "module m; class C #(int N = 2); static function int f(); return N; endfunction endclass int x; initial x = C::f(); endmodule", "invalid-expression"},
		{"defaulted scope", "module m; class C #(int N = 2); static function int f(); return N; endfunction endclass int x; initial x = C #()::f(); endmodule", ""},
		{"mailbox put ok", "module m; mailbox #(int) mb = new; initial mb.put(3); endmodule", ""},
		{"untyped mailbox", "module m; mailbox mb = new; initial mb.put(\"s\"); endmodule", ""},
		{"instance own type", "module sub; typedef struct {int A;} t; t v; endmodule module top; sub s1(); initial s1.v = s1.v; endmodule", ""},
	}
	for _, c := range cases {
		got := codes(checkSrc(t, c.src))
		if ds := checkNames(t, c.src); len(ds) > 0 {
			if got != "" {
				got += ","
			}
			got += codes(ds)
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSameClassSpecialization(t *testing.T) {
	g := &Class{Name: "Box"}
	n := &Symbol{Name: "N", Kind: SymParameter}
	val := func(v int64) map[*Symbol]Const { return map[*Symbol]Const{n: intConst(svint.FromInt64(32, v))} }
	a := &Class{Name: "Box", Generic: g, params: val(1)}
	b := &Class{Name: "Box", Generic: g, params: val(2)}
	a2 := &Class{Name: "Box", Generic: g, params: val(1)}
	other := &Class{Name: "Other"}
	for _, c := range []struct {
		x, y *Class
		want bool
	}{{a, a2, true}, {a, b, false}, {a, g, true}, {g, b, true}, {a, other, false}} {
		if got := sameClass(c.x, c.y); got != c.want {
			t.Errorf("sameClass(%v, %v) = %v, want %v", c.x, c.y, got, c.want)
		}
		if got := c.x.DerivesFrom(c.y); got != c.want {
			t.Errorf("DerivesFrom(%v, %v) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

// A specialization is its parameters, not how they print (LRM 8.25): a type
// parameter is told apart by matching types (6.22.1), so two enums named e_t
// in two packages give two specializations and one enum under two names gives
// one; a typed value parameter by its value converted to the parameter's type,
// so 5 and 3'd5 of an int parameter are one; an untyped one also by the type of
// its value (6.20.2). A typed parameter's value is evaluated in the context
// of its type, as an assignment to it (10.8, 11.6.1): 8'hFF + 8'h01 of an int
// is 256 and '1 is -1. One declared only signed or unsigned keeps the size of
// its value (6.20.2): 4'd5 and 5 differ. A parameter left at its default is
// the same as the default written out, in every form of parameter (8.25 b).
// A default worked out without the values it names
// (P's V) is not taken for every specialization. Each pair is also hashed
// alike when it is one type, as elaboration finds specializations by
// Fingerprint.
func TestSpecializationIdentity(t *testing.T) {
	m, c := model(t, `package a; typedef enum {X, Y} e_t; endpackage
package b; typedef enum {P, Q} e_t; endpackage
package pk;
  class C #(type T = int, int N = 1); T v; endclass
  class B #(bit [3:0] N = 1); endclass
  class U #(parameter N = 1); endclass
  typedef a::e_t f_t;
  typedef C #(a::e_t) ca;
  typedef C #(b::e_t) cb;
  typedef C #(f_t) cf;
  typedef C #(int, 5) c5;
  typedef C #(int, 3'd5) c35;
  typedef C #(.N(2 + 3)) cexpr;
  typedef C #(int, 6) c6;
  typedef B #(1) b1;
  typedef B #(17) b17;
  typedef U #(5) u5;
  typedef U #(3'd5) u35;
  typedef C #(C #(int)) cci;
  typedef C #(C #(int, 1)) cci1;
  typedef C #(C #(byte)) ccb;
  typedef C #(C #(C #(int))) ccci;
  class I #(int N = 0); endclass
  typedef I #(8'hFF + 8'h01) i256;
  typedef I #(256) i256b;
  typedef I #(0) i0;
  typedef I #('1) iones;
  typedef I #(-1) im1;
  typedef I #(1) i1;
  class L #(logic [3:0] N = 1); endclass
  typedef L #('x) lx;
  typedef L #(4'bx) lx4;
  typedef L #(4'bz) lz;
  class S #(parameter signed N = 0); endclass
  typedef S #(4'd5) s45;
  typedef S #(4'sd5) s45s;
  typedef S #(5) s5;
  class V #(parameter unsigned N = 0); endclass
  typedef V #(4'sd5) v45s;
  typedef V #(4'd5) v45;
  typedef V #(5) v5;
  class R #(parameter [3:0] N = 0); endclass
  typedef R #(1) r1;
  typedef R #(17) r17;
  class W #(int K = 4, bit [K-1:0] N = 0); endclass
  typedef W #(4, 17) w417;
  typedef W #(4, 1) w41;
  typedef W #(8, 17) w817;
  typedef W #(8, 1) w81;
  class T2 #(type T = int, T N = 0); endclass
  typedef T2 #(byte, 300) t300;
  typedef T2 #(byte, 44) t44;
  class A #(int X [2] = '{1, 2}); endclass
  typedef A #('{1, 2}) a12;
  typedef A #('{1, 2}) a12b;
  typedef A #('{1, 3}) a13;
  class D1 #(int P = 5); endclass
  typedef D1 #() d1; typedef D1 #(5) d1e; typedef D1 #(6) d1x;
  class D2 #(parameter P = 5); endclass
  typedef D2 #() d2; typedef D2 #(5) d2e; typedef D2 #(3'd5) d2x;
  class D3 #(parameter P = 1.5); endclass
  typedef D3 #() d3; typedef D3 #(1.5) d3e; typedef D3 #(2.5) d3x;
  class D4 #(parameter P = "ab"); endclass
  typedef D4 #() d4; typedef D4 #("ab") d4e; typedef D4 #("ac") d4x;
  class D5 #(parameter signed P = 5); endclass
  typedef D5 #() d5; typedef D5 #(5) d5e; typedef D5 #(4'd5) d5x;
  class D6 #(parameter unsigned P = 4'd5); endclass
  typedef D6 #() d6; typedef D6 #(4'd5) d6e; typedef D6 #(5) d6x;
  class D7 #(parameter [3:0] P = 5); endclass
  typedef D7 #() d7; typedef D7 #(21) d7e; typedef D7 #(6) d7x;
  class D8 #(type T = int); endclass
  typedef D8 #() d8; typedef D8 #(int) d8e; typedef D8 #(byte) d8x;
  class D9 #(type T = byte, T P = 3); endclass
  typedef D9 #() d9; typedef D9 #(byte, 3) d9e; typedef D9 #(byte, 4) d9x; typedef D9 #(shortint, 3) d9y;
  class D10 #(int A = 1, parameter B = 2); endclass
  typedef D10 #(1) d10; typedef D10 #(1, 2) d10e; typedef D10 #(1, 3'd2) d10x;
  typedef C #(d2) cd2; typedef C #(D2 #(5)) cd2e; typedef C #(D2 #(6)) cd2x;
  class P #(type K = int, type V = C #(K)); K k; V v; endclass
  typedef P #(int) pd;
  typedef P #(int, C #(byte)) pb;
endpackage
module top; endmodule`)
	pk := defScope(t, m, c, "pk")
	class := func(name string) *Class {
		ty, ds := m.ResolveType(pk, &ast.Type{Name: name})
		cl, ok := Resolve(ty).(*Class)
		if !ok || len(ds) != 0 || cl.Generic == nil {
			t.Fatalf("%s: %v %v", name, ty, ds)
		}
		return cl
	}
	for _, tc := range []struct {
		x, y string
		same bool
	}{
		{"ca", "cb", false},
		{"ca", "cf", true},
		{"c5", "c35", true},
		{"c5", "cexpr", true},
		{"c5", "c6", false},
		{"b1", "b17", true},
		{"u5", "u35", false},
		{"cci", "cci1", true},
		{"cci", "ccb", false},
		{"cci", "ccci", false},
		{"pd", "pb", false},
		{"i256", "i256b", true},
		{"i256", "i0", false},
		{"iones", "im1", true},
		{"iones", "i1", false},
		{"lx", "lx4", true},
		{"lx", "lz", false},
		{"s45", "s45s", true},
		{"s45", "s5", false},
		{"v45s", "v45", true},
		{"v45", "v5", false},
		{"r1", "r17", true},
		{"w417", "w41", true},
		{"w817", "w81", false},
		{"t300", "t44", true},
		{"d1", "d1e", true}, {"d1", "d1x", false},
		{"d2", "d2e", true}, {"d2", "d2x", false},
		{"d3", "d3e", true}, {"d3", "d3x", false},
		{"d4", "d4e", true}, {"d4", "d4x", false},
		{"d5", "d5e", true}, {"d5", "d5x", false},
		{"d6", "d6e", true}, {"d6", "d6x", false},
		{"d7", "d7e", true}, {"d7", "d7x", false},
		{"d8", "d8e", true}, {"d8", "d8x", false},
		{"d9", "d9e", true}, {"d9", "d9x", false}, {"d9", "d9y", false},
		{"d10", "d10e", true}, {"d10", "d10x", false},
		{"cd2", "cd2e", true}, {"cd2", "cd2x", false},
		{"a12", "a12b", true},
		{"a12", "a13", false},
	} {
		x, y := class(tc.x), class(tc.y)
		if got := Matches(x, y); got != tc.same {
			t.Errorf("Matches(%s, %s) = %v, want %v", tc.x, tc.y, got, tc.same)
		}
		if got := Assignment(x, y) == Assignable; got != tc.same {
			t.Errorf("Assignment(%s, %s) assignable = %v, want %v", tc.x, tc.y, got, tc.same)
		}
		if tc.same && Fingerprint(x) != Fingerprint(y) {
			t.Errorf("Fingerprint(%s) != Fingerprint(%s)", tc.x, tc.y)
		}
	}
}

// A value given to a class parameter with an explicit type that cannot be
// assigned to it is reported where it is written, once, wherever the
// specialization is named (LRM 6.20.2): whatever filled the model's cache
// first. A value whose type is not known here is left alone.
func TestClassOverrideNotAssignable(t *testing.T) {
	src := `package pk;
  typedef enum {X, Y} e_t;
  class C #(e_t P = X); typedef int t; static int s = 1; endclass
  interface class IC #(e_t P = X); endclass
endpackage
module top #(parameter U = 1, parameter type TT = int);
  import pk::*;
  typedef int a_t [2];
  localparam a_t Q = '{1, 2};
  class D #(int N = 0); endclass
  C #(1) h;
  typedef C #(1) td;
  class E extends C #(1); endclass
  class F implements IC #(1); endclass
  localparam int A = C #(1)::s;
  typedef C #(1)::t ut;
  class G #(type T = int); endclass
  G #(C #(1)) g;
  D #(Q) dq;
  C #(Y) ok1;
  D #(5) ok2;
  C #(U) unknown1;
  C #(TT'(1)) unknown2;
  td x; ut u; E e;
  initial begin e = new; h = e; x = h; end
endmodule
`
	want := []int{11, 12, 13, 14, 15, 16, 18, 19}
	lines := func(ds []diag.Diagnostic) []int {
		var out []int
		for _, d := range ds {
			out = append(out, d.Range.Line+1)
			if d.Clause != "6.20.2" {
				t.Errorf("clause %q: %v", d.Clause, d)
			}
		}
		return out
	}
	if got := lines(checkNames(t, src)); !slices.Equal(got, want) {
		t.Errorf("CheckNames: errors on lines %v, want %v", got, want)
	}
	// The types made first, by statements and a query, the check finds the
	// same; nothing else is said of a handle of the class.
	m, _ := model(t, src)
	if ds := m.CheckStatements(); len(ds) != 0 {
		t.Errorf("CheckStatements: %v", ds)
	}
	if got := lines(m.CheckNames()); !slices.Equal(got, want) {
		t.Errorf("CheckNames after CheckStatements: errors on lines %v, want %v", got, want)
	}
}

// Only a selected default reads the property (LRM 6.20.1, 8.23, 11.2.1).
func TestClassDefaultProperty(t *testing.T) {
	for _, tc := range []struct{ decl, expr, clause string }{
		{"static int", "z", "11.2.1"},
		{"static const int", "z+1", "11.2.1"},
		{"static int", "A#(N)::z", "11.2.1"},
		{"static const int", "A#(3)::z", "11.2.1"},
		{"int", "$bits(z)", "8.23"},
		{"int", "$bits(A#(N)::z)", "8.23"},
		{"static int", "$bits(z)", ""},
		{"static const int", "$bits(A#(N)::z)", ""},
		{"localparam int", "z", ""},
	} {
		for _, arg := range []string{"", "5", ".M(5)"} {
			src := "class A #(int N=3); " + tc.decl + " z=5;" +
				"class C #(int M=" + tc.expr + "); typedef bit [M:1] V; endclass endclass " +
				"module top; A#(9)::C#(" + arg + ")::V x; endmodule"
			ds := checkNames(t, src)
			if arg == "" && tc.clause != "" {
				if len(ds) != 1 || ds[0].Clause != tc.clause {
					t.Errorf("%s: want %s, got %v", src, tc.clause, ds)
				}
			} else if len(ds) != 0 {
				t.Errorf("%s: %v", src, ds)
			}
		}
	}
}

// A struct pattern key names a field. Only the value reads a property
// of the same name (LRM 10.9.2, 11.2.1).
func TestClassDefaultPatternValue(t *testing.T) {
	const src = `typedef struct packed {int z;} rec;
class A #(int N=3);
  static int z=5;
  class C #(rec M='{z:z}); typedef bit [M.z:1] V; endclass
endclass
module top; A#(9)::C#(.M())::V x; endmodule`
	if ds := checkNames(t, src); len(ds) != 1 || ds[0].Code != diag.CodeNotConstant || ds[0].Range.Character != 22 {
		t.Fatalf("expected a nonconstant value at the second z, got %v", ds)
	}
}
