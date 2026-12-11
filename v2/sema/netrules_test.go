package sema

import "testing"

// Declaration rules of LRM chapter 6: nets, const, chandle, nettype, $cast.
func TestDeclarationRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"real net", "module m; wire real w; endmodule", "invalid-type"},
		{"two-state net", "module m; wire int w; endmodule", "invalid-type"},
		{"four-state net", "module m; wire logic [3:0] w; wire [1:0] v; endmodule", ""},
		{"charge strength on a wire", "module m; wire (large) w; endmodule", "invalid-type"},
		{"charge strength on a trireg", "module m; trireg (large) w; endmodule", ""},
		{"highz both", "module m; logic a; wire (highz0, highz1) w = a; endmodule", "invalid-type"},
		{"same value strengths", "module m; logic a; wire (strong1, weak1) w = a; endmodule", "invalid-type"},
		{"good strengths", "module m; logic a; wire (strong0, weak1) w = a; wire (highz0, strong1) v = a; endmodule", ""},
		{"const assigned", "module m; const int C = 5; initial C = 6; endmodule", "assign-to-constant"},
		{"const without a value", "module m; const int C; endmodule", "invalid-type"},
		{"chandle driven", "module m; chandle h; assign h = null; endmodule", "invalid-lvalue"},
		{"nettype of string", "module m; nettype string snet; endmodule", "invalid-type"},
		{"nettype of real", "module m; nettype real rnet; endmodule", ""},
		{"real bitwise", "module m; real a, b, c; initial c = a & b; endmodule", "invalid-expression"},
		{"real modulus", "module m; real a, b, c; initial c = a % b; endmodule", "invalid-expression"},
		{"real arithmetic", "module m; real a, b, c; initial c = a * b + a / b; endmodule", ""},
		{"$cast to a constant", "module m; typedef enum { A, B } e_t; initial void'($cast(A, 1)); endmodule", "invalid-expression"},
		{"$cast with one argument", "module m; int i; initial void'($cast(i)); endmodule", "argument-count"},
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
