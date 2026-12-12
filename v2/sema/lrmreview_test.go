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

// Rules of LRM clauses 25.5, 23.2.2.3 and 23.5 that the LRM suite review found
// svparse not checking.
func TestLRMReviewRules2(t *testing.T) {
	const bus = "interface bus #(parameter int W = 4); logic req, ack; modport master (output req, input ack); modport mon (input req); endinterface\n"
	top := func(mod string) string { return "module top; bus i (); " + mod + " u (.b(i)); endmodule\n" }
	cases := []struct {
		name, src, want string
	}{
		{"listed member", bus + "module m (bus.master b); initial b.req = b.ack; endmodule\n" + top("m"), ""},
		{"hidden member", bus + "module m (bus.mon b); logic x; initial x = b.ack; endmodule\n" + top("m"), "invalid-expression"},
		{"hidden member written", bus + "module m (bus.mon b); initial b.ack = 1; endmodule\n" + top("m"), "invalid-expression"},
		{"input written", bus + "module m (bus.master b); initial b.ack = 1; endmodule\n" + top("m"), "assign-to-input"},
		{"input written continuously", bus + "module m (bus.master b); assign b.ack = 1; endmodule\n" + top("m"), "assign-to-input"},
		{"parameter through modport", bus + "module m (bus.mon b); localparam int X = b.W; endmodule\n" + top("m"), ""},
		{"no modport sees all", bus + "module m (bus b); initial b.ack = 1; endmodule\n" + top("m"), ""},
		{"ref variable port", "module m (ref logic a); endmodule", ""},
		{"ref net port", "module m (ref wire a); endmodule", "invalid-type"},
		{"non-ANSI extern with (.*)", "extern module m (a, b); module m (.*); input a; output b; endmodule", ""},
		{"ANSI extern with (.*)", "extern module m (input a, output b); module m (.*); endmodule", ""},
		{"ANSI extern with (.*) redeclared", "extern module m (input a); module m (.*); input a; endmodule", "invalid-type"},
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
