package elab

import (
	"slices"
	"testing"
)

// The enums of a header have the values each instance gives them, and are
// judged with those (LRM 6.19), also in the default of a parameter that an
// instance overrides.
func TestEnumsOfAHeaderPerInstance(t *testing.T) {
	const range1 = `the value of enum member "A" does not fit the base type, which holds 0 to 1`
	for _, tc := range []struct {
		name, src string
		want      []string
	}{
		{"values", "module s #(int W = 4, type T = enum {A = W, B}) (input enum {C = W * 2, D} q); localparam int k = $bits(enum {E = B + 1, F}); if (A != W || B != W + 1 || C != 2 * W || D != 2 * W + 1 || F != W + 3) $error(\"wrong\"); endmodule module m; s u(); s #(9) v(); s #(7, int) w(); endmodule", nil},
		{"values of a function", "module s #(int W = 4); function int f(enum {A = W, B} x = A); return B; endfunction if (f() != W + 1) $error(\"wrong\"); endmodule module m; s u(); s #(9) v(); endmodule", nil},
		{"values of a class", "class C #(int W = 4, enum {A = 2, B} p = B, int k = $bits(enum {D = W, E})); localparam int x = p, y = E; endclass module m; if (C#(1)::x != 3 || C#(1)::y != 2 || C#(6)::y != 7) $error(\"wrong\"); endmodule", nil},
		{"values in a loop header", "module m; for (genvar i = 0; i < $bits(enum {A = $bits(i), B}) - 30; i++) begin : g if (B != 33) $error(\"wrong\"); end endmodule", nil},

		{"port", "module s #(int W = 4) (input enum logic [W-1:0] {A = 3, B = 0} p); endmodule module m; s #(1) u(.p()); endmodule", []string{range1}},
		{"port, as declared", "module s #(int W = 1) (input enum logic [W-1:0] {A = 3, B = 0} p); endmodule module m; s #(4) u(.p()); endmodule", nil},
		{"parameter in use", "module s #(int W = 4, type T = enum logic [W-1:0] {A = 3, B = 0}); T x; endmodule module m; s #(1) u(); endmodule", []string{range1}},
		{"parameter overridden", "module s #(int W = 4, type T = enum logic [W-1:0] {A = 3, B = 0}); T x; endmodule module m; s #(1, int) u(); endmodule", []string{range1}},
		{"parameter overridden, as declared", "module s #(int W = 1, type T = enum logic [W-1:0] {A = 3, B = 0}); T x; endmodule module m; s #(4, int) u(); endmodule", nil},
		{"parameter overridden, name used", "module s #(int W = 4, type T = enum logic [W-1:0] {A = 3, B = 0}); T x; localparam int y = B; endmodule module m; s #(1, int) u(); endmodule", []string{range1}},
		{"class parameter in use", "class C #(int W = 4, type T = enum logic [W-1:0] {A = 3, B = 0}); T x; endclass module m; C#(1) c; endmodule", []string{range1}},
		{"class parameter overridden", "class C #(int W = 4, type T = enum logic [W-1:0] {A = 3, B = 0}); T x; endclass module m; C#(1, int) c; endmodule", []string{range1}},
		{"class parameter overridden, name used", "class C #(int W = 4, type T = enum logic [W-1:0] {A = 3, B = 0}); T x; int y = B; endclass module m; C#(1, int) c; endmodule", []string{range1}},
	} {
		_, ds := elaborate(t, tc.src, Options{Tops: []string{"m"}, CheckAssignments: true})
		var got []string
		for _, d := range ds {
			got = append(got, d.Message)
			if d.Clause != "6.19" {
				t.Errorf("%s: %v", tc.name, d)
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
