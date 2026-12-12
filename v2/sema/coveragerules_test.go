package sema

import "testing"

// Covergroup rules of LRM chapter 19.
func TestCoverageRules(t *testing.T) {
	const hdr = "module m (input logic [3:0] v, a, input int n); "
	cases := []struct {
		name, body, want string
	}{
		{"bins count variable", "covergroup cg; coverpoint v { bins b[n] = {[0:15]}; } endgroup", "invalid-type"},
		{"bins count constant", "covergroup cg; coverpoint v { bins b[4] = {[0:15]}; } endgroup", ""},
		{"ignore_bins default", "covergroup cg; coverpoint v { ignore_bins ig = default; } endgroup", "invalid-type"},
		{"single item cross", "covergroup cg; ca: coverpoint a; cross ca; endgroup", "invalid-type"},
		{"two item cross", "covergroup cg; ca: coverpoint a; cb: coverpoint v; cross ca, cb; endgroup", ""},
		{"type option in an instance", "covergroup cg; type_option.per_instance = 1; coverpoint a; endgroup", "invalid-type"},
		{"unknown option", "covergroup cg; option.nosuch = 1; coverpoint a; endgroup", "invalid-type"},
		{"known options", "covergroup cg; option.per_instance = 1; type_option.weight = 2; coverpoint a; endgroup", ""},
		{"new argument count", "covergroup cg (int k); coverpoint a; endgroup cg c = new;", "argument-count"},
		{"new with an argument", "covergroup cg (int k); coverpoint a; endgroup cg c = new(1);", ""},
		{"sample argument count", "covergroup cg with function sample (logic x); coverpoint x; endgroup cg c = new; initial c.sample();", "argument-count"},
		{"unknown method", "covergroup cg; coverpoint a; endgroup cg c = new; initial c.nosuch();", "invalid-expression"},
		{"extends unknown", "class E; covergroup extends nosuch; endgroup endclass", "invalid-type"},
	}
	for _, c := range cases {
		src := hdr + c.body + " endmodule"
		if c.name == "extends unknown" {
			src = "module m; " + c.body + " endmodule"
		}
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
