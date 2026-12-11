package sema

import "testing"

// Sequence, property and assertion rules of LRM chapter 16.
func TestAssertionRules(t *testing.T) {
	const hdr = "module m (input logic clk, a, b); "
	cases := []struct {
		name, src, want string
	}{
		{"matching end label", hdr + "sequence s; a; endsequence : s endmodule", ""},
		{"recursive sequence", hdr + "sequence s; a ##1 s; endsequence endmodule", "invalid-expression"},
		{"recursive property without advance", hdr + "property p; a and p; endproperty endmodule", "invalid-expression"},
		{"recursive property with advance", hdr + "property p; a and nexttime p; endproperty endmodule", ""},
		{"property argument count", hdr + "property p(x, y); x |-> y; endproperty assert property (@(posedge clk) p(a)); endmodule", "invalid-expression"},
		{"sequence argument count", hdr + "sequence s1(x, y); x ##1 y; endsequence sequence s2; s1(a); endsequence endmodule", "invalid-expression"},
		{"default argument", hdr + "sequence s1(x, y = b); x ##1 y; endsequence sequence s2; s1(a); endsequence endmodule", ""},
		{"eventually without a range", hdr + "property p; eventually a; endproperty endmodule", "invalid-expression"},
		{"s_always unbounded", hdr + "property p; s_always [1:$] a; endproperty endmodule", "invalid-expression"},
		{"s_eventually", hdr + "property p; s_eventually a; endproperty endmodule", ""},
		{"disable iff in a sequence", hdr + "sequence s; disable iff (b) a; endsequence endmodule", "invalid-expression"},
		{"variable delay", hdr + "int n; sequence s; a ##n b; endsequence endmodule", "invalid-expression"},
		{"parameter delay", hdr + "localparam int N = 2; sequence s; a ##N b; endsequence endmodule", ""},
		{"reversed delay", hdr + "sequence s; a ##[3:1] b; endsequence endmodule", "invalid-expression"},
		{"variable repetition", hdr + "int n; sequence s; a[*n]; endsequence endmodule", "invalid-expression"},
		{"reversed repetition", hdr + "sequence s; a[*3:1]; endsequence endmodule", "invalid-expression"},
		{"unknown sequence method", hdr + "sequence s; a; endsequence property p; s.nosuch; endproperty endmodule", "invalid-expression"},
		{"sequence method", hdr + "sequence s; a; endsequence property p; s.triggered; endproperty endmodule", ""},
		{"$past count variable", hdr + "int n; assert property (@(posedge clk) $past(a, n) == a); endmodule", "invalid-expression"},
		{"$past negative", hdr + "assert property (@(posedge clk) $past(a, -1) == a); endmodule", "invalid-expression"},
		{"$rose without argument", hdr + "assert property (@(posedge clk) $rose()); endmodule", "argument-count"},
		{"no clock", hdr + "assert property (a |-> b); endmodule", "invalid-expression"},
		{"clock written", hdr + "assert property (@(posedge clk) a |-> b); endmodule", ""},
		{"default clocking", hdr + "default clocking @(posedge clk); endclocking assert property (a |-> b); endmodule", ""},
		{"expect in a function", hdr + "function void f(); expect (@(posedge clk) a); endfunction endmodule", "invalid-expression"},
		{"overlapping across clocks", "module m (input logic c1, c2, a, b); property p; @(posedge c1) a |-> @(posedge c2) b; endproperty endmodule", "invalid-expression"},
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
