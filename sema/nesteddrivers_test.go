package sema

import (
	"slices"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// What a nested element that has no instance writes drives nothing outside it: one
// with ports that nothing instantiates is ignored (LRM 23.4). The conflicts are those
// of drivers that are both in the design (LRM 6.5, 9.2.2.2), and of any two in one
// element, which every instance of it would have.
func TestDriversInNestedElements(t *testing.T) {
	for _, r := range []struct {
		name, src string
		want      []int
	}{
		{"ignored assign", "module top; logic k;\n module n(input a); assign k = a; endmodule\n assign k = 0;\nendmodule", nil},
		{"ignored always", "module top; logic k;\n module n(input a); always_comb k = a; endmodule\n assign k = 0;\nendmodule", nil},
		{"ignored conn", "module d(output logic o); assign o = 1; endmodule\nmodule top; logic k;\n module n(input a); d x(.o(k)); endmodule\n assign k = 0;\nendmodule", nil},
		{"implicit", "module top; logic k;\n module n; assign k = 1; endmodule\n assign k = 0;\nendmodule", []int{3}},
		{"implicit always", "module top; logic k;\n module n; always_comb k = 1; endmodule\n assign k = 0;\nendmodule", []int{3}},
		{"implicit conn", "module d(output logic o); assign o = 1; endmodule\nmodule top; logic k;\n module n; d x(.o(k)); endmodule\n assign k = 0;\nendmodule", []int{4}},
		{"instantiated", "module top; logic k;\n module n(input a); assign k = a; endmodule\n n u(1);\n assign k = 0;\nendmodule", []int{4}},
		{"unselected", "module top; logic k;\n module n(input a); assign k = a; endmodule\n if (0) begin : g n u(1); end\n assign k = 0;\nendmodule", nil},
		{"in ignored only by ignored", "module top; logic k;\n module n(input a); assign k = a; endmodule\n module m(input b); n u(b); endmodule\n assign k = 0;\nendmodule", nil},
		{"own", "module top;\n module n(input a); logic k; assign k = a;\n assign k = 0; endmodule\nendmodule", []int{3}},
		{"two outside", "module top; logic k;\n module n(input a); endmodule\n assign k = 0;\n assign k = 1;\nendmodule", []int{4}},
		{"nested in implicit", "module top; logic k;\n module n; module m; assign k = 1; endmodule endmodule\n assign k = 0;\nendmodule", []int{3}},
		{"output of a nested module", "module top; logic k;\n module n(output logic o); assign o = 1; endmodule\n n u(.o(k));\n assign k = 0;\nendmodule", []int{4}},
		{"output of a module that a nested one hides", "module n(output logic o); assign o = 1; endmodule\nmodule top; logic k;\n module n(input logic o); endmodule\n n u(.o(k));\n assign k = 0;\nendmodule", nil},
		// A null port has a place in the list (LRM 23.2.2.1, 23.3.2.1).
		{"input after a null port", "module d(, i, o); input i; output logic o; assign o = i; endmodule\nmodule top; logic k, l;\n d u( , k, l);\n assign k = 0;\nendmodule", nil},
		{"output after a null port", "module d(, i, , o); input i; output logic o; assign o = i; endmodule\nmodule top; logic k, l;\n d u( , k, , l);\n assign l = 0;\nendmodule", []int{4}},
		{"interface", "module top; logic k;\n interface n; assign k = 1; endinterface\n assign k = 0;\nendmodule", nil},
	} {
		var lines []int
		for _, d := range checkSrc(t, r.src) {
			if d.Code == diag.CodeMultipleDrivers {
				lines = append(lines, d.Range.Line+1)
			}
		}
		if !slices.Equal(lines, r.want) {
			t.Errorf("%s: conflicts on lines %v, want %v", r.name, lines, r.want)
		}
	}
}
