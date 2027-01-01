package driver

import (
	"context"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// Table 11-1 (LRM 11.3) applies to explicit case equality even when only
// the type argument of a particular instance makes an operand real.
func TestRealCaseEquality(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		want         int
	}{
		{"both operators", "module top; localparam bit v = 1.0 === 1 && 2 !== 2.0; endmodule", 2},
		{"alias", "module top; typedef shortreal S; S a; wire y = a !== 0; endmodule", 1},
		{"realtime", "module top; realtime t; function bit f(); return 0 === t; endfunction endmodule", 1},
		{"generate", "module top; if (1.5 !== 1.5) begin : g wire y; end endmodule", 1},
		{"specialized", "module m #(type T=int); T a; initial if (a === a) ; endmodule module top; m#(real) u(); m#(int) v(); endmodule", 1},
		{"unused default", "module m #(type T=real); T a; initial if (a === a) ; endmodule module top; m#(int) u(); endmodule", 0},
		{"untyped default", "module top #(parameter P=1.0); wire y = P === 1; endmodule", 1},
		{"integral override", "module m #(parameter P=1.0, Q=P); localparam R=Q+0; wire y = R === 1; endmodule module top; m#(1) u(); endmodule", 0},
		{"real override", "module m #(parameter P=1, Q=P); localparam R=Q+0; wire y = R === 1; endmodule module top; m#(1.0) u(); endmodule", 1},
		{"real iterator", "module m #(type T=int); T a[3], b[$]; initial b = a.find with (item === 0); endmodule module top; m#(real) u(); endmodule", 1},
		{"integral iterator", "module m #(type T=real); T a[3], b[$]; initial b = a.find with (item === 0); endmodule module top; m#(int) u(); endmodule", 0},
		{"legal", "module top; string s; real r; initial if (s !== s && r == 1 && 0 != r && 1'bx === 1'bz) ; endmodule", 0},
		{"unresolved", "module top; initial if (missing === 1.0) ; endmodule", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := write(t, t.TempDir(), "top.sv", tc.source)
			res, err := Analyze(context.Background(), Options{Files: []string{file}, Elaborate: true})
			if err != nil {
				t.Fatal(err)
			}
			got := 0
			for _, d := range res.Diagnostics {
				if tc.name == "unresolved" && d.Code == diag.CodeUndeclared {
					continue
				}
				if d.Code != diag.CodeInvalidExpression || d.Clause != "11.3" {
					t.Errorf("unexpected diagnostic %v", d)
				}
				got++
			}
			if got != tc.want {
				t.Errorf("want %d case equality diagnostics, got %v", tc.want, res.Diagnostics)
			}
		})
	}
}
