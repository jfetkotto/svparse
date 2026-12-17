package sema

import "testing"

func TestEnumRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"valid", `module m; typedef enum {A, B, C} e_t; e_t v; e_t w;
  enum logic [2:0] {X = 3'h2, Y = 3'h3} k;
  enum integer {P = 0, Q = 32'bx, R = 5} z;
  initial begin v = A; w = v; v = e_t'(1); v = (w == A) ? B : C; k = X; end endmodule`, ""},
		{"sized value of the wrong width", "module m; enum logic [2:0] {G = 4'h2} k; endmodule", "invalid-enum-value"},
		{"x in a 2-state enum", "module m; enum bit [1:0] {a = 0, b = 2'bxx} v; endmodule", "invalid-enum-value"},
		{"x in the default int enum", "module m; enum {a = 'x} v; endmodule", "invalid-enum-value"},
		{"value after x", "module m; enum integer {a = 0, b = {32{1'bx}}, c} v; endmodule", "invalid-enum-value"},
		{"integer into an enum", "module m; typedef enum {a, b} e; e v; initial v = 1; endmodule", "cast-required"},
		{"nonblocking too", "module m; typedef enum {a, b} e; e v; initial v <= 1; endmodule", "cast-required"},
		{"another enum into an enum", "module m; typedef enum {a, b} e; typedef enum {c, d} f; e v; initial v = c; endmodule", "cast-required"},
		{"arithmetic assignment", "module m; typedef enum {a, b} e; e v; initial v += 1; endmodule", "cast-required"},
		{"enum into an integer", "module m; typedef enum {a, b} e; e v; int i; initial i = v * 4; endmodule", ""},
		// LRM 6.19: each member's value is in range, once.
		{"values that fit", "module m; typedef enum bit [1:0] {a, b, c, d} e; typedef enum byte {m1 = -128, m2 = 127} f; typedef enum {r[3] = 5} g; endmodule", ""},
		{"minus one in an unsigned 32-bit base", "module m; typedef enum bit [31:0] {a = -1} e; typedef enum int unsigned {b = -1} f; endmodule", ""},
		{"minus one in a 4-bit base", "module m; typedef enum bit [3:0] {a = -1} e; endmodule", "invalid-enum-value"},
		{"value out of range", "module m; typedef enum bit [1:0] {a = 4} e; endmodule", "invalid-enum-value"},
		{"increment overflows", "module m; typedef enum bit [1:0] {a = 3, b} e; endmodule", "invalid-enum-value"},
		{"too many unvalued members", "module m; typedef enum bit [1:0] {a, b, c, d, e5} e; endmodule", "invalid-enum-value"},
		{"duplicate value", "module m; typedef enum {a = 1, b = 1} e; endmodule", "invalid-enum-value"},
		{"duplicate by increment", "module m; typedef enum {a = 2, b = 1, c} e; endmodule", "invalid-enum-value"},
		{"duplicate in a range", "module m; typedef enum {r[2] = 1, s = 2} e; endmodule", "invalid-enum-value"},
		{"real base", "module m; typedef enum real {a} e; endmodule", "invalid-enum-value"},
		// LRM 6.19 footnote 19: a type name for a bit, logic or reg may take a
		// packed dimension, and the vector it makes is unsigned (LRM 7.4.1).
		{"named scalar base with a dimension", "module m; typedef logic b_t; typedef enum b_t [1:0] {a, b, c, d} e; localparam int W = $bits(e); if (W != 2) $error(\"W\"); endmodule", ""},
		{"named scalar base with a dimension holds 2 bits", "module m; typedef logic b_t; typedef enum b_t [1:0] {a, b, c, d, e5} e; endmodule", "invalid-enum-value"},
		{"named signed scalar base with a dimension is unsigned", "module m; typedef reg signed b_t; typedef enum b_t [3:0] {a = -2} e; endmodule", "invalid-enum-value"},
		{"named 2-state scalar base with a dimension", "module m; typedef bit b_t; typedef enum b_t [1:0] {a = 2'bxx} e; endmodule", "invalid-enum-value"},
		// LRM 6.16, 6.19.5: built-in methods take a fixed number of arguments.
		{"string method arguments", `module m; string s; int n; initial begin n = s.len(); s.putc(0, 1); n = s.getc(0); s = s.substr(0, 1); s.itoa(5); end endmodule`, ""},
		{"len with an argument", "module m; string s; int n; initial n = s.len(1); endmodule", "argument-count"},
		{"putc with one argument", "module m; string s; initial s.putc(0); endmodule", "argument-count"},
		{"enum method arguments", "module m; typedef enum {a, b} e; e v; int n; initial begin v = v.first(); v = v.next(); v = v.next(2); n = v.num(); end endmodule", ""},
		{"first with an argument", "module m; typedef enum {a, b} e; e v; initial v = v.first(1); endmodule", "argument-count"},
		{"num with an argument", "module m; typedef enum {a, b} e; e v; int n; initial n = v.num(1); endmodule", "argument-count"},
		{"next with two arguments", "module m; typedef enum {a, b} e; e v; initial v = v.next(1, 2); endmodule", "argument-count"},
	}
	for _, c := range cases {
		comp := NewCompilation(Options{})
		comp.AddFile(parseFile(t, "t.sv", c.src))
		m := comp.Model()
		if got := codes(append(m.CheckStatements(), m.CheckNames()...)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
