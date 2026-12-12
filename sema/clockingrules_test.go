package sema

import "testing"

// Clocking block rules of LRM chapter 14.
func TestClockingRules(t *testing.T) {
	const hdr = "module m (input logic clk, rst); logic a, b; "
	cases := []struct {
		name, body, want string
	}{
		{"cycle delay without a default", "initial ##1;", "invalid-type"},
		{"cycle delay with a default", "default clocking @(posedge clk); endclocking initial ##1;", ""},
		{"unknown default clocking", "default clocking nosuch;", "invalid-type"},
		{"default clocking by name", "clocking c @(posedge clk); endclocking default clocking c;", ""},
		{"two default clockings", "default clocking c1 @(posedge clk); endclocking default clocking c2 @(negedge clk); endclocking", "invalid-type"},
		{"two default disables", "default disable iff rst; default disable iff !rst;", "invalid-type"},
		{"two global clockings", "global clocking g1 @(posedge clk); endclocking global clocking g2 @(negedge clk); endclocking", "invalid-type"},
		{"blocking drive", "clocking cb @(posedge clk); output a; endclocking initial cb.a = 1;", "invalid-type"},
		{"nonblocking drive", "clocking cb @(posedge clk); output a; endclocking initial cb.a <= 1;", ""},
		{"continuous drive", "clocking cb @(posedge clk); output a; endclocking assign cb.a = b;", "invalid-type"},
		{"drive of an input", "clocking cb @(posedge clk); input a; endclocking initial cb.a <= 1;", "invalid-type"},
		{"clocking without an event", "clocking cb; input a; endclocking", "invalid-type"},
		{"negative skew", "clocking cb @(posedge clk); input #(-1) a; endclocking", "invalid-type"},
		{"positive skew", "clocking cb @(posedge clk); input #1 a; endclocking", ""},
		{"output expression", "clocking cb @(posedge clk); output o = a + b; endclocking", "invalid-type"},
		{"unknown clockvar", "clocking cb @(posedge clk); input a; endclocking int n; initial n = cb.nosuch;", "invalid-type"},
		{"known clockvar", "clocking cb @(posedge clk); input a; endclocking int n; initial n = cb.a;", ""},
	}
	for _, c := range cases {
		src := hdr + c.body + " endmodule"
		got := codes(checkSrc(t, src))
		if ds := checkNames(t, src); len(ds) > 0 {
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
