package sema

import "testing"

// Rules of LRM clauses 16.13.2, 18.5.5, 26.2 and 26.3 that the LRM suite review
// found svparse getting wrong.
func TestLRMReviewRules1(t *testing.T) {
	const pkg = "package p; int a; endpackage\n"
	cases := []struct {
		name, src, want string
	}{
		{"multiclocked overlapping implication", "module m (input logic c1, c2, a, b); property p; @(posedge c1) a |-> @(posedge c2) b; endproperty assert property (p); endmodule", ""},
		{"multiclocked nonoverlapping implication", "module m (input logic c1, c2, a, b); assert property (@(posedge c1) a |=> @(posedge c2) b); endmodule", ""},
		{"real antecedent", "module m; class C; real r; rand int b; constraint c { r -> b == 1; } endclass endmodule", ""},
		{"real if condition", "module m; class C; real r; rand int b; constraint c { if (r) b == 1; } endclass endmodule", ""},
		{"net in a package", "package p; wire w; tri [3:0] t; endpackage", ""},
		{"net with assignment in a package", "package p; wire w = 1'b0; endpackage", "invalid-type"},
		{"variable with initializer in a package", "package p; logic v = 1'b0; endpackage", ""},
		{"use before wildcard import", pkg + "module m; initial a = 1; import p::*; endmodule", "undeclared-identifier"},
		{"use after wildcard import", pkg + "module m; import p::*; initial a = 1; endmodule", ""},
		{"use before import finds the unit", pkg + "int a; module m; initial a = 1; import p::*; endmodule", ""},
		{"local declaration first", pkg + "module m; import p::*; int a; initial a = 1; endmodule", ""},
		{"declaration after import made visible", pkg + "module m; import p::*; initial a = 1; int a; endmodule", "duplicate-declaration"},
		{"use before declaration without import", "module m; initial a = 1; int a; endmodule", "undeclared-identifier"},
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
