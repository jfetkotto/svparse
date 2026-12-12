package elab

import "testing"

// A string literal compared with a string is a string (LRM 6.16), in constant
// expressions too.
func TestStringLiteralComparisons(t *testing.T) {
	mustElab(t, `module m;
  localparam string S = "xy";
  localparam bit A = S == "xy", B = "xz" > S, C = (S) != {"x", "y"};
  if (S == "xy") begin : yes int a; end
  logic [(S == "no") ? 3 : 1:0] v;
  initial yes.a = A + B + C;
endmodule`, Options{CheckAssignments: true})
}

// Operands an operator cannot take together are reported in assignments and
// conditions, unless a class's base is unknown.
func TestIncompatibleOperands(t *testing.T) {
	for _, src := range []string{
		"module m; int a; initial a = 3 * null; endmodule",
		"module m; chandle c; initial if (c == 1) ; endmodule",
		"module m; class x; endclass class y; endclass x a; y b; bit r; initial r = a == b; endmodule",
	} {
		if _, ds := elaborate(t, src, Options{CheckAssignments: true}); len(ds) == 0 {
			t.Errorf("%q: no diagnostic", src)
		}
	}
	mustElab(t, "module m; class x; endclass class y extends uvm_object; endclass x a; y b; initial if (a == b) ; endmodule", Options{CheckAssignments: true})
}

// Only a string literal converts to a string by itself; other integral values
// need a cast (LRM 6.16).
func TestIntegralToString(t *testing.T) {
	mustElab(t, `module m;
  string a = "x", b = {"x", "y"}, c = 1 ? "p" : "q", q[$] = {"a", "b"};
  string d; bit [7:0] v;
  initial begin d = "z"; d = string'(v); q.push_back("c"); end
endmodule`, Options{CheckAssignments: true})
	for _, src := range []string{
		"module m; string s = 5; endmodule",
		"module m; string s; bit [7:0] v; initial s = v; endmodule",
	} {
		if _, ds := elaborate(t, src, Options{CheckAssignments: true}); len(ds) == 0 {
			t.Errorf("%q: no diagnostic", src)
		}
	}
}
