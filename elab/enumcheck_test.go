package elab

import (
	"slices"
	"testing"
)

// The values of an enum are judged for every specialization the design names,
// if only as the prefix of a member, and whether or not assignments are
// checked (LRM 6.19, 8.25).
func TestEnumValuesOfNamedSpecializations(t *testing.T) {
	const class = "class C #(int n = 5); typedef enum {A = n, B = 1} e; localparam int V = n; static function int f(); return n; endfunction class I; int z; endclass endclass\n"
	const wrong = `enum member "B" has the same value 1 as "A"`
	for _, tc := range []struct {
		name, src string
		bad       bool
	}{
		{"handle", "module m; C#(1) c; endmodule", true},
		{"type", "module m; C#(1)::e v; endmodule", true},
		{"typedef", "module m; typedef C#(1)::e t; t v; endmodule", true},
		{"typedef of the class", "module m; typedef C#(1) t; t::e v; endmodule", true},
		{"nested class", "module m; C#(1)::I v; endmodule", true},
		{"member", "module m; int i; initial i = C#(1)::B; endmodule", true},
		{"parameter", "module m; int i = C#(1)::V; endmodule", true},
		{"function", "module m; int i; initial i = C#(1)::f(); endmodule", true},
		{"override", "module s #(int p = 1); endmodule module m; s #(C#(1)::V) u(); endmodule", true},
		{"override of a type", "module s #(type t = int); endmodule module m; s #(C#(1)) u(); endmodule", true},
		{"port connection", "module s(input int p); endmodule module m; s u(C#(1)::V); endmodule", true},
		{"condition", "module m; if (C#(1)::V == 1) begin : g int z; end endmodule", true},
		{"selected block", "module m; if (1) begin : g int i = C#(1)::V; end endmodule", true},
		{"iteration of a loop", "module m; for (genvar g = 0; g < 2; g++) begin : b int i = C#(g)::V; end endmodule", true},
		{"value of an instance", "module s #(int p = 5); int i = C#(p)::V; endmodule module m; s #(1) u(); endmodule", true},
		{"package", "package p; localparam int X = C#(1)::V; endpackage module m; endmodule", true},
		{"through another class", "class D #(int k = 5); C#(k)::e v; endclass module m; int i; D#(1) d; endmodule", true},
		{"through another class only named", "class D #(int k = 5); typedef C#(k) T; localparam int W = 1; endclass module m; int i = D#(1)::W; endmodule", true},
		{"argument of another class", "class D #(type T = int); localparam int W = 1; endclass module m; int i = D#(C#(1))::W; endmodule", true},
		{"base", "class D extends C#(1); endclass module m; D d; endmodule", true},

		{"none", "module m; endmodule", false},
		{"values apart", "module m; int i = C#(2)::V; C#(3) c; endmodule", false},
		{"block not selected", "module m; if (0) begin : g int i = C#(1)::V; end endmodule", false},
		{"module with no instance", "module s #(int p = 1); if (p > 1) begin : g C#(p - 1) c; end endmodule module m; s #(1) u(); endmodule", false},
		{"class as declared", "class D #(int k = 1); C#(k)::e v; endclass module m; D#(2) d; endmodule", false},
		{"class not named", "class D #(int k = 1); C#(k)::e v; endclass module m; endmodule", false},
	} {
		for _, check := range []bool{false, true} {
			_, ds := elaborate(t, class+tc.src, Options{Tops: []string{"m"}, CheckAssignments: check})
			var got, want []string
			for _, d := range ds {
				got = append(got, d.Message)
				if d.Clause != "6.19" || d.Range.Line != 0 {
					t.Errorf("%s: %v", tc.name, d)
				}
			}
			if tc.bad {
				want = []string{wrong}
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s, assignments checked %v: got %q, want %q", tc.name, check, got, want)
			}
		}
	}
}
