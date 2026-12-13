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
