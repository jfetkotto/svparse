package sema

import "testing"

// Operator and expression rules of LRM chapter 11.
func TestOperatorRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"sized concat operands", "module m; logic [31:0] v; initial v = {32'd1}; endmodule", ""},
		{"unsized operands for an array", "module m; int a [] = {1, 2}; endmodule", ""},
		{"negative replication", "module m; logic [7:0] v; initial v = {-1{1'b1}}; endmodule", "invalid-expression"},
		{"variable replication", "module m; int n; logic [7:0] v; initial v = {n{1'b1}}; endmodule", "invalid-expression"},
		{"x replication", "module m; logic [7:0] v; initial v = {1'bx{1'b1}}; endmodule", "invalid-expression"},
		{"zero replication alone", "module m; logic [7:0] v; initial v = {0{1'b1}}; endmodule", "invalid-expression"},
		{"zero replication in a concatenation", "module m; logic [7:0] v; initial v = {{0{1'b1}}, 8'd3}; endmodule", ""},
		{"empty inside set", "module m; int a; bit r; initial r = a inside {}; endmodule", "invalid-expression"},
		{"streaming a real", "module m; real r; logic [63:0] w; initial w = {>> {r}}; endmodule", "invalid-expression"},
		{"variable slice size", "module m; logic [7:0] a, w; int n; initial w = {<< n {a}}; endmodule", "invalid-expression"},
		{"zero slice size", "module m; logic [7:0] a, w; initial w = {<< 0 {a}}; endmodule", "invalid-expression"},
		{"slice size", "module m; logic [7:0] a, w; initial w = {<< 4 {a}}; endmodule", ""},
		{"increment in assign", "module m; int a, b; assign b = a++; endmodule", "invalid-expression"},
		{"wildcard equality of a real", "module m; real a; bit r; initial r = a ==? 1.0; endmodule", "invalid-expression"},
		{"bit select of a scalar", "module m; logic a, r; initial r = a[0]; endmodule", "invalid-expression"},
		{"bit select of a vector", "module m; logic [3:0] a; logic r; initial r = a[0]; endmodule", ""},
		{"select of an expression", "module m; logic [7:0] a, b, r; initial r = (a + b)[0]; endmodule", "invalid-expression"},
		{"select of a concatenation", "module m; logic [7:0] a, b; logic [3:0] r; initial r = {a, b}[9:6]; endmodule", ""},
		{"recursive let", "module m; let f(x) = f(x); endmodule", "invalid-expression"},
		{"let with an unknown name", "module m; let f(x) = x + nosuch; endmodule", "undeclared-identifier"},
		{"let argument count", "module m; let f(x, y) = x + y; int r; initial r = f(1); endmodule", "argument-count"},
		{"let with a default", "module m; let f(x, y = 2) = x + y; int r; initial r = f(1); endmodule", ""},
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
