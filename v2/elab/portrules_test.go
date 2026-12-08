package elab

import "testing"

// A non-ANSI header may name a port twice, tying two places to one declaration
// (LRM 23.2.2.1).
func TestRepeatedPortHasTwoPlaces(t *testing.T) {
	mustElab(t, "module same_input (a, a); input a; endmodule\nmodule top; wire w; same_input s (w, w); endmodule", Options{CheckAssignments: true})
}
