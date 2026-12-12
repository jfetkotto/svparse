package sema

import "testing"

// Rules of LRM chapters 21, 24, 31, 32, 33 and 35.
func TestProgramConfigAndTimingRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"always in a program", "program p; logic clk; always @(posedge clk) ; endprogram", "invalid-statement"},
		{"initial in a program", "program p; initial ; endprogram", ""},
		{"program instantiates a module", "module m; endmodule program p; m u (); endprogram", "invalid-instance"},
		{"config two defaults", "module top; endmodule config c; design top; default liblist a; default liblist b; endconfig", "duplicate-declaration"},
		{"config unknown cell", "config c; design nosuch; endconfig", "unknown-module"},
		{"config", "module top; endmodule config c; design top; default liblist a; endconfig", ""},
		{"edge descriptor", "module m (input d, clk); specify $setup(d, edge [22] clk, 1); endspecify endmodule", "invalid-expression"},
		{"edge descriptor ok", "module m (input d, clk); specify $setup(d, edge [01] clk, 1); endspecify endmodule", ""},
		{"limit variable", "module m (input d, clk); int lim; specify $setup(d, posedge clk, lim); endspecify endmodule", "invalid-expression"},
		{"notifier net", "module m (input d, clk); wire ntf; specify $setup(d, posedge clk, 1, ntf); endspecify endmodule", "invalid-expression"},
		{"notifier variable", "module m (input d, clk); reg ntf; specify $setup(d, posedge clk, 1, ntf); endspecify endmodule", ""},
		{"$fopen arguments", "module m; int fd; initial fd = $fopen(); endmodule", "argument-count"},
		{"$value$plusargs", "module m; int n; initial n = $value$plusargs(\"x=%d\"); endmodule", "argument-count"},
		{"$sdf_annotate", "module m; initial $sdf_annotate(); endmodule", "argument-count"},
		{"export twice", "module m; function int f(int a); return a; endfunction export \"DPI-C\" function f; export \"DPI-C\" function f; endmodule", "duplicate-declaration"},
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
