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
