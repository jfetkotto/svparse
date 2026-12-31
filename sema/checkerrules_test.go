package sema

import "testing"

// Checker rules of LRM chapter 17.
func TestCheckerRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"inout port", "checker c (inout logic a); endchecker", "invalid-type"},
		{"ref port", "checker c (ref logic a); endchecker", "invalid-type"},
		{"output port", "checker c (output logic o); endchecker", ""},
		{"net in a checker", "checker c; wire w; endchecker", "invalid-type"},
		{"task in a checker", "checker c; task t; endtask endchecker", "invalid-type"},
		{"function in a checker", "checker c; function void f(); endfunction endchecker", ""},
		{"module in a checker", "module sub; endmodule checker c; sub u(); endchecker", "invalid-type"},
		{"recursive checker", "checker c (logic a); c u (a); endchecker", "invalid-type"},
		{"inferred clock misuse", "checker c (logic a, logic b = $inferred_clock + 1); endchecker", "invalid-type"},
		{"inferred clock default", "checker c (logic a, logic b = $inferred_clock); endchecker", ""},
		{"blocking assign in always_ff", "checker c (logic clk, a); bit v; always_ff @(posedge clk) v = a; endchecker", "invalid-type"},
		{"nonblocking assign in always_ff", "checker c (logic clk, a); bit v; always_ff @(posedge clk) v <= a; endchecker", ""},
		{"too many ports", "checker c (logic a); endchecker module m (input logic a, b); c u (a, b); endmodule", "invalid-instance"},
		{"unknown port", "checker c (logic a); endchecker module m (input logic a); c u (.nosuch(a)); endmodule", "invalid-instance"},
		{"output given an expression", "checker c (output logic o); endchecker module m (input logic a, b); c u (a & b); endmodule", "invalid-instance"},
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

func TestCheckerAssignmentStrength(t *testing.T) {
	for _, tc := range []struct{ item, want string }{
		{"assign (weak0,weak0) y=i;", "invalid-type"},
		{"if (1) begin assign (weak0,weak0) y=i; end", "invalid-type"},
		{"assign (weak0,weak1) y=i;", ""},
		{"if (1) begin assign (weak0,weak1) y=i; end", ""},
	} {
		src := "module m(input wire i, output wire y); checker ck; " + tc.item + " endchecker ck c(); endmodule"
		if got := codes(checkNames(t, src)); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.item, got, tc.want)
		}
	}
}
