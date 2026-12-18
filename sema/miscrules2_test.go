package sema

import "testing"

// Rules of LRM chapters 3, 20, 25, 27 and 30.
func TestElementRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"timeunit twice", "module m; timeunit 1ns; timeunit 1ps; endmodule", "invalid-type"},
		{"timeunit after a declaration", "module m; int x; timeunit 1ns; endmodule", "invalid-type"},
		{"timeunit repeated, matching", "module m; timeunit 1ns; int x; timeunit 1ns; endmodule", ""},
		{"timeprecision repeated, matching", "module m; timeunit 1ns / 1ps; int x; timeprecision 1ps; endmodule", ""},
		{"combined form repeated", "module m; timeunit 1ns / 1ps; int x; timeunit 1ns / 1ps; endmodule", ""},
		{"timeunit repeated, differing", "module m; timeunit 1ns; int x; timeunit 1ps; endmodule", "invalid-type"},
		{"combined repeat, differing precision", "module m; timeunit 1ns / 1ps; int x; timeunit 1ns / 10ps; endmodule", "invalid-type"},
		{"first timeprecision after a declaration", "module m; timeunit 1ns; int x; timeprecision 1ps; endmodule", "invalid-type"},
		{"interface repeat", "interface i; timeprecision 1ps; wire w; timeprecision 1ps; endinterface", ""},
		{"timeunit magnitude", "module m; timeunit 3ns; endmodule", "invalid-type"},
		{"precision coarser", "module m; timeunit 1ps; timeprecision 1ns; endmodule", "invalid-type"},
		{"timeunit with precision", "module m; timeunit 1ns / 1ps; endmodule", ""},
		{"always in the unit", "int x; always @(x) ; module m; endmodule", "invalid-statement"},
		{"$time argument", "module m; time t; initial t = $time(1); endmodule", "argument-count"},
		{"$finish arguments", "module m; initial $finish(1, 2, 3); endmodule", "argument-count"},
		{"dist seed", "module m; integer n; initial n = $dist_uniform(5, 1, 10); endmodule", "invalid-expression"},
		{"modport unknown signal", "interface b; logic req; modport p (output nosuch); endinterface", "undeclared-identifier"},
		{"modport import unknown", "interface b; modport p (import nosuch); endinterface", "undeclared-identifier"},
		{"modport", "interface b; logic req; modport p (output req); endinterface", ""},
		{"interface member unknown", "interface i; logic a; endinterface module m (i x); initial x.nosuch = 1; endmodule", "undeclared-identifier"},
		{"virtual interface new", "interface b; endinterface module t; virtual b v; initial v = new; endmodule", "class-rule"},
		{"virtual interface of another", "interface a; endinterface interface b; endinterface module t; a ai (); b bi (); virtual a v; initial v = bi; endmodule", "incompatible-types"},
		{"path source an output", "module m (input a, output y, z); specify (y => z) = 1; endspecify endmodule", "invalid-expression"},
		{"path destination an input", "module m (input a, b, output y); specify (a => b) = 1; endspecify endmodule", "invalid-expression"},
		{"parallel path widths", "module m (input [3:0] a, output [1:0] y); specify (a => y) = 1; endspecify endmodule", "invalid-expression"},
		{"path delay variable", "module m (input a, output y); int d; specify (a => y) = d; endspecify endmodule", "invalid-expression"},
		{"ifnone edge path", "module m (input a, output y); specify ifnone (posedge a => y) = 1; endspecify endmodule", "invalid-expression"},
		{"path", "module m (input a, output y); specify (a => y) = 1; endspecify endmodule", ""},
		{"genvar step", "module m; genvar i, j; for (i = 0; i < 4; j++) begin : g end endmodule", "invalid-statement"},
		{"nested genvar", "module m; genvar i; for (i = 0; i < 2; i++) begin : g for (i = 0; i < 2; i++) begin : h end end endmodule", "invalid-statement"},
		{"genvar outside", "module m; genvar i; wire [3:0] w; assign w = i; endmodule", "invalid-expression"},
		{"two defaults", "module m; case (1) default: wire a; default: wire b; endcase endmodule", "invalid-statement"},
		{"loop", "module m; genvar i; wire [3:0] w; for (i = 0; i < 4; i++) begin : g assign w[i] = 1'b0; end endmodule", ""},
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
