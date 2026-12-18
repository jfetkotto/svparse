package sema

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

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
		{"nettype delay", "module m; nettype real rn; rn #3 a; rn #(1:2:3) b; rn #(2) c; endmodule", ""},
		{"nettype delay list", "module m; nettype real rn; rn #(1, 2) a; endmodule", "invalid-type"},
		{"delay on a variable", "module m; typedef int w_t; w_t #3 a; endmodule", "invalid-type"},
		{"delay on a package-qualified nettype", "package p; nettype real rn; endpackage module m; p::rn #3 a; endmodule", "invalid-type"},
		{"(.*) takes the imports of its extern", "package p; typedef logic [3:0] t; endpackage extern module m import p::*; (input t a); module m (.*); endmodule", ""},
		{"DPI open array formal", `module m; import "DPI-C" function void f(bit [] a, logic [] b [3:1]); endmodule`, ""},
		{"DPI open array beside a sized dimension", `module m; import "DPI-C" function void f(bit [] [1:3] a); endmodule`, "invalid-type"},
		{"packed dimension without a range outside a DPI import", "module m; function void f(bit [] a); endfunction endmodule", "invalid-type"},
		{"(.*) without an extern", "module m (.*); input a; output b; endmodule", "undeclared-identifier"},
		{"primitive (.*) without an extern", "primitive p (.*); output o; input a; table 0 : 1; endtable endprimitive", "undeclared-identifier"},
		{"primitive (.*) with an extern", "extern primitive p (o, a); primitive p (.*); output o; input a; table 0 : 1; endtable endprimitive", ""},
		{"primitive (.*) with a module's extern", "extern module p (o, a); primitive p (.*); output o; input a; table 0 : 1; endtable endprimitive", "undeclared-identifier"},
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

// TestLRMReviewPositions checks that an error sits on the construct that is out
// of place (0-based line and UTF-16 column of its start).
func TestLRMReviewPositions(t *testing.T) {
	cases := []struct {
		name, src  string
		line, char int
	}{
		{"end label without begin label (9.3.4)", "module m;\n  initial begin\n  end : a\nendmodule", 2, 8},
		{"second default of a case generate (27.5)", "module m;\n  case (1)\n    default: wire a;\n    default: wire b;\n  endcase\nendmodule", 3, 4},
		{"default on a non-ANSI port (23.2.2.4)", "module m (a);\n  input a = 1;\nendmodule", 1, 12},
	}
	for _, c := range cases {
		ds := append(checkSrc(t, c.src), checkNames(t, c.src)...)
		var errs []diag.Diagnostic
		for _, d := range ds {
			if d.Severity == diag.Error {
				errs = append(errs, d)
			}
		}
		if len(errs) != 1 || errs[0].Range.Line != c.line || errs[0].Range.Character != c.char {
			t.Errorf("%s: got %+v, want one error at %d:%d", c.name, errs, c.line, c.char)
		}
	}
}

// A nonblocking assignment cannot write an automatic variable (LRM 10.4.2),
// but may write a static one, a member of an automatic struct's static
// counterpart, or a property reached through an automatic handle.
func TestNonblockingToAutomatic(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"automatic task variable", "module m; task automatic t; int x; x <= 1; endtask endmodule", "invalid-lvalue"},
		{"automatic function argument", "module m; function automatic void f(output int o); o <= 1; endfunction endmodule", "invalid-lvalue"},
		{"variable declared automatic", "module m; initial begin automatic int x; x <= 1; end endmodule", "invalid-lvalue"},
		{"select of an automatic vector", "module m; task automatic t; logic [3:0] v; v[1] <= 1; endtask endmodule", "invalid-lvalue"},
		{"loop variable", "module m; initial for (int i = 0; i < 2; i++) i <= 1; endmodule", "invalid-lvalue"},
		{"class method local", "module m; class C; task t; int x; x <= 1; endtask endclass endmodule", "invalid-lvalue"},
		{"static task variable", "module m; task t; int x; x <= 1; endtask endmodule", ""},
		{"module variable from an automatic task", "module m; int x; task automatic t; x <= 1; endtask endmodule", ""},
		{"static variable in an automatic task", "module m; task automatic t; static int x; x <= 1; endtask endmodule", ""},
		{"property through an automatic handle", "module m; class C; int p; endclass task automatic t; C h; h.p <= 1; endtask endmodule", ""},
		{"class property from a method", "module m; class C; int p; task t; p <= 1; endtask endclass endmodule", ""},
		{"block variable in an always block", "module m; logic clk; always @(posedge clk) begin int x; x <= 1; end endmodule", ""},
	}
	for _, c := range cases {
		got := codes(checkSrc(t, c.src))
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// A cross declares CrossValType, a struct with a member per coverpoint, and
// CrossQueueType, a queue of them, visible only in its body (LRM 19.6.1.3).
func TestCrossTypes(t *testing.T) {
	const head = "module m (input logic [3:0] a, input logic [7:0] b); covergroup cg; ca: coverpoint a; cb: coverpoint b; "
	cases := []struct {
		name, src, want string
	}{
		{"members", head + "x: cross ca, cb { function CrossQueueType f(); CrossValType t; t.ca = 1; t.cb = 2; f.push_back(t); endfunction bins s = f(); } endgroup endmodule", ""},
		{"unknown member", head + "x: cross ca, cb { function void f(); CrossValType t; t.cc = 1; endfunction } endgroup endmodule", "undeclared-identifier"},
		{"outside the cross", head + "x: cross ca, cb; endgroup CrossValType v; endmodule", "undeclared-identifier"},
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

// $typename resolves a typedef back to the type it names, also inside an
// array (LRM 20.6.1).
func TestTypenameResolvesTypedefs(t *testing.T) {
	m, c := model(t, `
module top;
  typedef bit node;
  typedef logic [7:0] byte_t;
  node [2:0] x;
  byte_t q [$];
endmodule
`)
	top := defScope(t, m, c, "top")
	for expr, want := range map[string]string{
		"$typename(node)":   "bit",
		"$typename(x)":      "bit [2:0]",
		"$typename(byte_t)": "logic [7:0]",
		"$typename(q)":      "logic [7:0] [$]",
	} {
		got, ds := m.Eval(top, parseExprText(t, expr), nil)
		if len(ds) != 0 || got.Str != want {
			t.Errorf("%s = %q %v, want %q", expr, got.Str, ds, want)
		}
	}
}

// A modport expression port, ".name(expr)", is reached by its own name
// through the modport, with the modport's direction (LRM 25.5.4).
func TestModportExpressionPorts(t *testing.T) {
	const bus = "interface bus; logic [7:0] data; logic ack; modport low (input .lo(data[3:0]), output .done(ack)); endinterface\n"
	cases := []struct {
		name, src, want string
	}{
		{"read and write", bus + "module dev (bus.low b); logic x; assign x = b.lo[0]; assign b.done = x; endmodule", ""},
		{"write an input", bus + "module dev (bus.low b); assign b.lo = 4'd1; endmodule", "assign-to-input"},
		{"unknown name", bus + "module dev (bus.low b); logic x; assign x = b.nope; endmodule", "undeclared-identifier"},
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
