package sema

import (
	"strings"
	"testing"
)

// A type cannot be defined in terms of itself, directly or through others
// (LRM 6.18). A struct that held itself once overflowed the stack or never
// finished.
func TestSelfContainingTypesAreReported(t *testing.T) {
	for _, body := range []string{
		"typedef struct { s_t x; } s_t;",
		"typedef struct { s_t x; } s_t; localparam s_t A = '{default: 0};",
		"typedef struct { s_t x; s_t y; } s_t; s_t v; initial v = 0;",
		"typedef struct s_t; typedef struct { s_t x[$]; } s_t; s_t v;",
		"typedef union { s_t x; int y; } s_t; s_t v;",
		"typedef struct packed { s_t [1:0] x; } s_t; s_t v;",
		"typedef struct { int a[s_t]; } s_t; s_t v;",
		"typedef struct a_t; typedef struct { a_t a; } b_t; typedef struct { b_t b; } a_t; b_t v;",
		"typedef struct { struct { s_t y; } n; } s_t; s_t v;",
		"typedef struct { logic [$bits(s_t)-1:0] x; } s_t; s_t v;",
		"typedef struct { logic x [$size(s_t)]; } s_t; s_t v;",
		"typedef struct { logic [s_t'(1):0] x; } s_t; s_t v;",
		"typedef struct { type(s_t) x; } s_t; s_t v;",
		"typedef struct b_t; typedef logic [$bits(b_t)-1:0] a_t; typedef struct { a_t x; } b_t; b_t v;",
		"typedef logic [$bits(a_t)-1:0] a_t; a_t v;",
		"typedef int a_t [$bits(a_t)]; a_t v;",
		"typedef struct { int x; } a_t [$bits(a_t)]; a_t v;",
		"typedef enum logic [$bits(e_t)-1:0] {A} e_t; e_t v;",
		"typedef enum int {A = $bits(e_t)} e_t; e_t v;",
	} {
		for _, src := range []string{
			"module m; " + body + " endmodule",
			"package p; " + body + " endpackage",
		} {
			if strings.Contains(src, "package") && strings.Contains(src, "initial") {
				continue
			}
			c := NewCompilation(Options{})
			c.AddFile(parseFile(t, "t.sv", src))
			m := c.Model()
			// The statement checks resolve the types, and the name checks
			// report them.
			m.CheckStatements()
			if got := codes(m.CheckNames()); !strings.Contains(got, "invalid-type") {
				t.Errorf("%s\ngot %q, want invalid-type", src, codes(m.CheckNames()))
			}
		}
	}
}

// A typedef that leads back to itself through an element type or an
// associative array's index type, closed by a later typedef, is reported (LRM
// 6.18). Such a type once became a cycle of types that overflowed the stack or
// never finished; the first is the shape FuzzElaborate found, in $unit.
func TestTypesThatHoldThemselvesThroughArraysAreReported(t *testing.T) {
	for _, src := range []string{
		"typedef struct { int k; } l_t [C]; typedef struct { l_t A; } c_t [C]; typedef c_t C; module m; C x; l_t y; endmodule",
		"typedef C; typedef struct { int k; } l_t [C]; typedef struct { l_t a; } c_t [C]; typedef c_t C; module m; C x; l_t y; endmodule",
		"typedef C; typedef int C [C]; typedef struct { C m; } s_t; module m; C x; s_t s; endmodule",
		"typedef C; typedef int a_t [C]; typedef a_t C; typedef struct { C m; } s_t; module m; C x; s_t s; endmodule",
		"typedef C; typedef C a_t [int]; typedef a_t C; typedef struct { C m; } s_t; module m; C x; s_t s; endmodule",
		"typedef C; typedef C q_t [$]; typedef q_t C; typedef struct { C m; } s_t; module m; C x; s_t s; endmodule",
		"typedef C; typedef C d_t []; typedef d_t C; typedef struct { C m; } s_t; module m; C x; s_t s; initial $display($bits(x)); endmodule",
		"typedef C; typedef C a_t [string]; typedef int C [a_t]; typedef struct { C m; } s_t; module m; C x; s_t s; endmodule",
		"module m; typedef C; typedef C q_t [$]; typedef q_t C; typedef struct { C m; } s_t; s_t x; C y; endmodule",
		"package p; typedef C; typedef int a_t [C]; typedef a_t C; typedef struct { C m; } s_t; endpackage module m; p::s_t s; p::C c; endmodule",
	} {
		c := NewCompilation(Options{})
		c.AddFile(parseFile(t, "t.sv", src))
		m := c.Model()
		m.CheckStatements()
		if got := codes(m.CheckNames()); !strings.Contains(got, "invalid-type") {
			t.Errorf("%s\ngot %q, want invalid-type", src, got)
		}
	}
}

// Arrays of a type, and arrays indexed by one, that do not lead back to the
// type being declared stay legal, a forward typedef completed before use
// included (LRM 6.18, 7.8).
func TestArraysOfOtherTypesAreNotSelfReferring(t *testing.T) {
	for _, src := range []string{
		"typedef int idx_t; typedef byte a_t [idx_t]; typedef a_t b_t [a_t]; typedef struct { a_t m; b_t n [$]; } s_t; module m; s_t s; b_t b; initial begin s.m[1] = 2; b[s.m] = s.m; end endmodule",
		"typedef C; typedef C q_t [$]; typedef int C; module m; q_t q; C c; initial q.push_back(c); endmodule",
		"typedef class K; typedef K kq_t [$]; typedef int ai_t [K]; class K; kq_t q; ai_t a; K n [K]; endclass module m; kq_t x; ai_t y; K k; initial begin k = new; x.push_back(k); y[k] = 1; end endmodule",
		"typedef class K; typedef K::T X; class K; typedef X Y; typedef int T; Y v; X w; endclass module m; X x; K k; initial begin k = new; x = k.v + k.w + $bits(X); end endmodule",
	} {
		c := NewCompilation(Options{})
		c.AddFile(parseFile(t, "t.sv", src))
		m := c.Model()
		if got := codes(m.CheckStatements()) + codes(m.CheckNames()); got != "" {
			t.Errorf("%s\ngot %q", src, got)
		}
	}
}

// A type parameter no instance can override is the type its default names,
// so a typedef that leads back to itself through one is reported (LRM 6.18).
func TestTypesThatHoldThemselvesThroughTypeParametersAreReported(t *testing.T) {
	for _, body := range []string{
		"typedef C; localparam type T = C; typedef T q_t [$]; typedef q_t C; C x;",
		"typedef C; localparam type T = C; typedef int q_t [T]; typedef q_t C; C x;",
		"typedef C; localparam type T = type(C); typedef T q_t [$]; typedef q_t C; C x;",
		"typedef C; localparam type T = C; typedef struct { T m; } C; C x;",
		"typedef C; localparam type T = C [$]; typedef T C; C x;",
		"typedef C; localparam type T = C; localparam type U = T; typedef U d_t []; typedef d_t C; C x;",
	} {
		for _, src := range []string{
			"module m; " + body + " endmodule",
			"module m #(parameter type P = int); " + body + " endmodule",
			"package p; " + body + " endpackage",
		} {
			c := NewCompilation(Options{})
			c.AddFile(parseFile(t, "t.sv", src))
			m := c.Model()
			m.CheckStatements()
			if got := codes(m.CheckNames()); !strings.Contains(got, "invalid-type") {
				t.Errorf("%s\ngot %q, want invalid-type", src, got)
			}
		}
	}
}

// A type parameter that names a type declared earlier, one an instance
// overrides, and one of a class or naming a specialisation, close no cycle.
func TestTypeParametersThatCloseNoCycleAreNotReported(t *testing.T) {
	for _, src := range []string{
		"module m; typedef int C; localparam type T = C; typedef T q_t [$]; typedef q_t D; D x; T y; endmodule",
		"module m #(parameter type T = int); typedef T q_t [$]; typedef q_t C; C x; endmodule module top; typedef byte b_t; m #(.T(b_t)) u (); m v (); endmodule",
		"class K #(type T = int); typedef T q_t [$]; localparam type U = q_t; U u; endclass module m; typedef byte b_t; localparam type T = K#(b_t)::q_t; T x; K#(T) k; endmodule",
		"module m; int v; localparam type T = type(v); typedef T q_t [$]; q_t q; localparam int W = $bits(T); endmodule",
		"module m; typedef C; localparam type T = int; typedef T C [$]; localparam type U = C; U x; endmodule",
		"package p; typedef int C; localparam type T = C; typedef T a_t [T]; endpackage module m; p::a_t a; p::T t; endmodule",
		"module m; typedef struct { int a; } s_t; localparam type T = s_t; typedef struct { T inner; } o_t; o_t o; localparam int W = $bits(o_t); endmodule",
		"class C; localparam type T = C; typedef T q_t [$]; q_t q; endclass module m; C c; endmodule",
		"module m; typedef C; localparam type T = C; typedef int C; T x; endmodule",
	} {
		c := NewCompilation(Options{})
		c.AddFile(parseFile(t, "t.sv", src))
		m := c.Model()
		if got := codes(m.CheckStatements()) + codes(m.CheckNames()); got != "" {
			t.Errorf("%s\ngot %q", src, got)
		}
	}
}

// A parameter's default that names a typedef declared below it, with no
// forward typedef before, refers to the type before its declaration (LRM
// 6.18).
func TestParameterDefaultNamesTypedefDeclaredBelow(t *testing.T) {
	for _, src := range []string{
		"module m; localparam type T = C; typedef int C; T x; endmodule",
		"module m; localparam type T = C [$]; typedef byte C; T x; endmodule",
		"module m; localparam int W = $bits(C); typedef int C; C x; endmodule",
		"module m #(parameter type T = q_t); typedef int q_t; T x; endmodule",
		"package p; localparam type T = C; typedef int C; endpackage module m; p::T x; endmodule",
	} {
		c := NewCompilation(Options{})
		c.AddFile(parseFile(t, "t.sv", src))
		if got := codes(c.Model().CheckNames()); got != "undeclared-identifier" {
			t.Errorf("%s\ngot %q, want undeclared-identifier", src, got)
		}
	}
}

// A typedef that names itself is reported once: as a use before its
// declaration where that check looks, and otherwise, after a forward typedef
// or in a scope it does not look in, as a type defined in terms of itself
// (LRM 6.18).
func TestTypedefNamingItselfIsReportedOnce(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{"typedef C C [$]; C x;", "undeclared-identifier"},
		{"typedef C C; C x;", "undeclared-identifier"},
		{"typedef C; typedef C C [$]; C x;", "invalid-type"},
		{"typedef C; typedef C C [3]; C x;", "invalid-type"},
		{"typedef C; typedef C C; C x;", "invalid-type"},
	} {
		for _, src := range []string{
			"module m; " + tc.body + " endmodule",
			"package p; " + tc.body + " endpackage",
		} {
			c := NewCompilation(Options{})
			c.AddFile(parseFile(t, "t.sv", src))
			if got := codes(c.Model().CheckNames()); got != tc.want {
				t.Errorf("%s\ngot %q, want %q", src, got, tc.want)
			}
		}
	}
	for _, src := range []string{
		"typedef C; typedef C C [$]; module m; C x; endmodule",
		"typedef C C [$]; module m; C x; endmodule",
		"class k; typedef C; typedef C C [$]; C x; endclass module m; k h; endmodule",
		"interface i; typedef C C; C x; endinterface module m; i u (); endmodule",
		"module m; if (1) begin : b typedef C; typedef C C [3]; C x; end endmodule",
	} {
		c := NewCompilation(Options{})
		c.AddFile(parseFile(t, "t.sv", src))
		if got := codes(c.Model().CheckNames()); got != "invalid-type" {
			t.Errorf("%s\ngot %q, want invalid-type", src, got)
		}
	}
}

// A forward typedef completed by another type is legal in every scope.
func TestForwardTypedefCompletedByAnotherType(t *testing.T) {
	for _, src := range []string{
		"module m; typedef C; typedef int C [$]; C x; endmodule",
		"typedef C; typedef byte C [3]; module m; C x; endmodule",
		"class k; typedef C; typedef int C; C x; endclass module m; k h; endmodule",
		"interface i; typedef C; typedef int C [2]; C x; endinterface module m; i u (); endmodule",
	} {
		c := NewCompilation(Options{})
		c.AddFile(parseFile(t, "t.sv", src))
		if got := codes(c.Model().CheckNames()); got != "" {
			t.Errorf("%s\ngot %q", src, got)
		}
	}
}

// Names in a parameter's value that refer to no type are not uses of a
// typedef of the same name declared below: a structure pattern's member keys
// (LRM 10.9.2), member selects, named arguments and package-qualified names.
// An array pattern's key may name a type (A.6.7.1), and is looked at.
func TestParameterNamesThatAreNotTypesAreLetBe(t *testing.T) {
	for _, src := range []string{
		"module m; typedef struct { int C; } s_t; localparam s_t S = '{C: 1}; typedef int C; C c; endmodule",
		"module m; typedef struct { int C; } s_t; localparam s_t S = s_t'{C: 3}; typedef int C; C c; endmodule",
		"module m; typedef struct { int C; } s_t; localparam s_t S [2] = '{'{C: 1}, '{C: 2}}; typedef int C; C c; endmodule",
		"module m; typedef struct { int C; } i_t; typedef struct { i_t C; } o_t; localparam o_t S = '{C: '{C: 1}}; typedef int C; C c; endmodule",
		"module m; typedef struct { int C; } s_t; localparam s_t S = '{C: 1}; localparam int W = S.C; typedef int C; C c; endmodule",
		"module m; function automatic int f(int C); return C; endfunction localparam int W = f(.C(2)); typedef int C; C c; endmodule",
		"package p; localparam int C = 1; endpackage module m; localparam int W = p::C; typedef int C; C c; endmodule",
	} {
		c := NewCompilation(Options{})
		c.AddFile(parseFile(t, "t.sv", src))
		if got := codes(c.Model().CheckNames()); got != "" {
			t.Errorf("%s\ngot %q", src, got)
		}
	}
	for _, src := range []string{
		"module m; localparam int A [2] = '{C: 1, default: 0}; typedef int C; C c; endmodule",
		"module m; typedef int a_t [2]; localparam a_t A = a_t'{C: 1, default: 0}; typedef int C; C c; endmodule",
		"module m; localparam int A [2] = '{C'(0): 1, default: 0}; typedef int C; C c; endmodule",
	} {
		c := NewCompilation(Options{})
		c.AddFile(parseFile(t, "t.sv", src))
		if got := codes(c.Model().CheckNames()); got != "undeclared-identifier" {
			t.Errorf("%s\ngot %q, want undeclared-identifier", src, got)
		}
	}
}

// A class is held by handle, so a struct may hold one that declares the struct.
func TestAClassHandleDoesNotMakeAStructHoldItself(t *testing.T) {
	src := "module m; class c; typedef struct { c h; int k; } s_t; s_t s; endclass endmodule"
	if got := codes(checkSrc(t, src)); got != "" {
		t.Errorf("got %q", got)
	}
}

// Referring to other types, or to a member that is only named like the type, is
// not referring to itself.
func TestTypesThatOnlyLookSelfReferring(t *testing.T) {
	for _, body := range []string{
		"typedef logic [3:0] n_t; typedef logic [$bits(n_t)-1:0] a_t; typedef struct { logic [$bits(a_t)-1:0] x; a_t y; } s_t; s_t v;",
		"typedef struct { int s_t; logic [3:0] y; } s_t; s_t v;",
		"typedef enum int {A, B = A + 5, C = int'(B) + 1} e_t; e_t v;",
		"typedef struct s_t; typedef s_t; typedef struct { int x; } s_t; s_t v;",
	} {
		c := NewCompilation(Options{})
		c.AddFile(parseFile(t, "t.sv", "module m; "+body+" endmodule"))
		if got := codes(c.Model().CheckNames()); got != "" {
			t.Errorf("%s\ngot %q", body, got)
		}
	}
}
