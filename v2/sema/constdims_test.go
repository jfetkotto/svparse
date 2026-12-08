package sema

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// A dimension must be constant whether or not anything uses the declaration.
func TestDimensionNamesAreConstant(t *testing.T) {
	for _, c := range []struct {
		body string
		bad  int
	}{
		{"int x; logic [x-1:0] v;", 1},
		{"int x; int a [x];", 1},
		{"int x; typedef logic [x:0] t;", 1},
		{"wire w; logic [w:0] v;", 1},
		{"sub s (); logic [s.P-1:0] v;", 1},
		{"parameter int N = 4; logic [N-1:0] v; int a [N], q [$], d [], h [int];", 0},
		{"logic [7:0] x; logic [$bits(x)-1:0] v;", 0},
		{"localparam int N = 4; logic [$clog2(N)-1:0] v;", 0},
		{"i b (); logic [b.P-1:0] v;", 0},
	} {
		m, _ := model(t, "interface i; localparam int P = 4; endinterface\nmodule sub; localparam int P = 4; endmodule\nmodule m; "+c.body+" endmodule")
		var got []diag.Diagnostic
		for _, d := range m.CheckNames() {
			if d.Code == diag.CodeNotConstant {
				got = append(got, d)
			}
		}
		if len(got) != c.bad {
			t.Errorf("%q: want %d, got %v", c.body, c.bad, got)
		}
	}
}
