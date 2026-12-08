package parser

import "testing"

// mustReport fails for each source the parser accepts without a diagnostic.
func mustReport(t *testing.T, srcs ...string) {
	t.Helper()
	for _, src := range srcs {
		if _, n := parseSource("n.sv", src); n == 0 {
			t.Errorf("accepted without a diagnostic: %s", src)
		}
	}
}

// A captured expression that does not parse is an error like any other.
func TestBadDeclarationExpressionsAreReported(t *testing.T) {
	mustReport(t,
		"module m; int a = ; endmodule",
		"module m; int a = 1 + ; endmodule",
		"module m; int a = 1 ); endmodule",
		"module m; wire c = 1 d = 0; endmodule",
		"module m; logic [3 0] a; endmodule",
		"module m; logic [1):0] a; endmodule",
		"module m; localparam int W = (4 * 2; endmodule",
		"module m; localparam A = ; endmodule",
		"module m; typedef enum {A B} e; endmodule",
		"module m; typedef enum {A = } e; endmodule",
		"module m #(parameter int W = 8 8) (); endmodule",
		"module m #(parameter W = ) (); endmodule",
		"module m (input logic [7::0] a); endmodule",
		"module m (input a = ); endmodule",
		"module m; function f(int a = ); endfunction endmodule",
		"module m; and g (o, a,); endmodule",
	)
}
