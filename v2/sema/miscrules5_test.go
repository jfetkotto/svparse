package sema

import "testing"

// Rules of LRM clauses 22.14, 23.10.1 and 27.6.
func TestGenerateSelectDefparamAndKeywordRules(t *testing.T) {
	const loop = "module m; for (genvar i = 0; i < 2; i++) begin : g wire w; end "
	cases := []struct {
		name, src, want string
	}{
		{"select past end", loop + "wire r = g[5].w; endmodule", "invalid-expression"},
		{"select in range", loop + "wire r = g[1].w; endmodule", ""},
		{"select below start", "module m; for (genvar i = 1; i < 3; i++) begin : g wire w; end wire r = g[0].w; endmodule", "invalid-expression"},
		{"select of a bounded loop with a parameter", "module m #(parameter N = 2); for (genvar i = 0; i < N; i++) begin : g wire w; end wire r = g[5].w; endmodule", ""},
		{"defparam above", "module sub #(parameter P = 1) (); endmodule module top; sub u (); if (1) begin : g defparam top.u.P = 2; end endmodule", "invalid-expression"},
		{"defparam below", "module sub #(parameter P = 1) (); endmodule module top; if (1) begin : g sub u (); defparam u.P = 2; end endmodule", ""},
		{"new keyword in old set", "`begin_keywords \"1364-1995\"\nmodule m; logic a; endmodule\n`end_keywords\n", "undeclared-identifier"},
		{"old keyword in old set", "`begin_keywords \"1364-1995\"\nmodule m; reg a; endmodule\n`end_keywords\n", ""},
		{"defparam in a module", "module sub #(parameter P = 1) (); endmodule module top; sub u (); defparam top.u.P = 2; endmodule", ""},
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
