package parser

import (
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// mustReport fails for each source the parser accepts without a diagnostic.
func mustReport(t *testing.T, srcs ...string) {
	t.Helper()
	for _, src := range srcs {
		if _, n := parseSource("n.sv", src); n == 0 {
			t.Errorf("accepted without a diagnostic: %s", src)
		}
	}
}

// mustAccept fails for each source the parser reports a diagnostic for.
func mustAccept(t *testing.T, srcs ...string) {
	t.Helper()
	for _, src := range srcs {
		if _, n := parseSource("n.sv", src); n != 0 {
			t.Errorf("rejected: %s", src)
		}
	}
}

// A captured expression that does not parse is an error like any other.
func TestBadDeclarationExpressionsAreReported(t *testing.T) {
	mustReport(t,
		"module m; int a = ; endmodule",
		"module m; int a = 1 + ; endmodule",
		"module m; int a = 1 ); endmodule",
		"module m; wire c = 1 d = 0; endmodule",
		"module m; logic [3 0] a; endmodule",
		"module m; logic [1):0] a; endmodule",
		"module m; localparam int W = (4 * 2; endmodule",
		"module m; localparam A = ; endmodule",
		"module m; typedef enum {A B} e; endmodule",
		"module m; typedef enum {A = } e; endmodule",
		"module m #(parameter int W = 8 8) (); endmodule",
		"module m #(parameter W = ) (); endmodule",
		"module m (input logic [7::0] a); endmodule",
		"module m (input a = ); endmodule",
		"module m; function f(int a = ); endfunction endmodule",
		"module m; and g (o, a,); endmodule",
	)
}

// Nothing between a construct and its terminator is skipped without a word.
func TestSkippedTokensAreReported(t *testing.T) {
	mustReport(t,
		"module m ); endmodule",
		"module m (input a) ); endmodule",
		"package p ); endpackage",
		"package automatic; endpackage",
		"package automatic static p; endpackage",
		"module m (input a,); endmodule",
		"module m; sub u (.a(x),); endmodule",
		"module m; sub u (.a(x) .b(y)); endmodule",
		"module m; sub u (a) v (b); endmodule",
		"module m; endmodule : n",
		"package p; endpackage : q",
		"class c; endclass : d",
		"module m; function f(); endfunction : g endmodule",
		"module m; task t(); endtask : u endmodule",
		"module m; initial begin : a end : b endmodule",
		"module m; if (1) begin : a end : b endmodule",
	)
}

func TestJunkAfterATypedefIsReported(t *testing.T) {
	mustReport(t,
		"module m; typedef int t ); endmodule",
		"module m; typedef enum {a} e ); endmodule",
		"module m; typedef TYPE ) ; endmodule",
	)
}

func TestBadRandsequenceAndClockingAreReported(t *testing.T) {
	mustReport(t,
		"module m; initial randsequence (main) main: @ ; endsequence endmodule",
		"module m; initial begin randsequence ) (main) main: a; a: {}; endsequence end endmodule",
		"module m; initial begin randsequence (main) main: a; a: { x = ; }; endsequence end endmodule",
		"module m; clocking c @(posedge k) ); endclocking endmodule",
		"module m; clocking c @(posedge k); input a ); endclocking endmodule",
		"module m; clocking c @(posedge k); default input #1 ); endclocking endmodule",
	)
}

// randsequence is a block of its own, wherever it is.
func TestRandsequenceExtent(t *testing.T) {
	for _, src := range []string{
		"module m; initial randsequence(main) main : a := 2; a : {}; endsequence endmodule",
		"module m; initial randsequence(main) main : rand join (0.5) a b; a : {}; b : {}; endsequence endmodule",
		"module m; initial begin randsequence(main) main : rand join a b; a : {}; b : {}; endsequence end endmodule",
		"module m; function void f(); randsequence(main) main : rand join a b; a : {}; b : {}; endsequence endfunction endmodule",
	} {
		if _, n := parseSource("r.sv", src); n != 0 {
			t.Errorf("%d errors: %s", n, src)
		}
	}
}

// An error found in something nested inside a body reaches the caller.
func TestNestedErrorsAreReported(t *testing.T) {
	mustReport(t,
		"module m; initial begin f = o.randomize() with (x) { ) x > 0; }; end endmodule",
		"module m; function void g(); f = o.randomize() with { x > ; }; endfunction endmodule",
		"module m; task t(); void'(std::randomize(a) with { ) }); endtask endmodule",
		"class c; function void g(); if (1) begin assert(randomize() with { a < ; }); end endfunction endclass",
		"module m; let ) op(x) = x; endmodule",
	)
}

func TestStructuralErrorsAreReported(t *testing.T) {
	mustReport(t,
		"module m; logic [3:] a; endmodule",
		"module m; if (a) begin end else begin end else begin end endmodule",
		"module m; end endmodule",
		"module m; endgenerate endmodule",
		"module m; assign #(1,2,3,4) a = b; endmodule",
		"package p; module m; endmodule endpackage",
		"module m; modport mp (input a); endmodule",
		"module m; generate generate endgenerate endgenerate endmodule",
		"module m; initial begin int a; a = 1; int b; end endmodule",
		"module m; function void f(); g(); int b; endfunction endmodule",
	)
}

func TestBadModportEntriesAreReported(t *testing.T) {
	mustReport(t,
		"interface i; modport m (a); endinterface",
		"interface i; modport m (input a b); endinterface",
		"interface i; modport m (import ); endinterface",
		"interface i; modport m (clocking ); endinterface",
		"interface i; modport m (input a, ) ); endinterface",
	)
}

// A virtual interface type is a data type wherever one is written (LRM 25.9);
// its broken forms are still reported.
// TestEmptyOverridesAndNamedConnectionsAreReported: only an ordered port
// connection may be left empty (LRM 23.3.2.1, A.4.1.1).
func TestEmptyOverridesAndNamedConnectionsAreReported(t *testing.T) {
	mustReport(t,
		"module m; sub #(.A(1),) u0 (); endmodule",
		"module m; sub #(1,) u0 (); endmodule",
		"module m; sub #(,1) u0 (); endmodule",
		"module m; sub #(1,,2) u0 (); endmodule",
		"module m; sub u0 (.a(x),); endmodule",
		"module m; sub u0 (, .a(x)); endmodule",
		"module m; sub u0 (.a(x),, .b(y)); endmodule",
		"module m #(parameter A = 1,) (); endmodule",
		"module m #(, parameter A = 1) (); endmodule",
		"class c #(type T = int,); endclass",
		"module m (input a,); endmodule",
	)
}

// TestPatternKeyWithDimensionsIsReported: a type key is a simple type (LRM
// A.6.7.1), so one with dimensions or a body is not one.
func TestPatternKeyWithDimensionsIsReported(t *testing.T) {
	mustReport(t,
		"module m; s_t a = '{logic [3:0]: 0}; endmodule",
		"module m; s_t a = '{bit [1:0][3:0]: 0, default: 1}; endmodule",
		"module m; s_t a = '{struct packed {logic x;}: 0}; endmodule",
	)
}

// TestPatternReplicationAmongItemsIsReported: "'{n{...}}" is a whole pattern,
// never one item of a list (LRM A.6.7.1 assignment_pattern).
func TestPatternReplicationAmongItemsIsReported(t *testing.T) {
	mustReport(t,
		"module m; int a [3] = '{1, 2{2}}; endmodule",
		"module m; int a [3] = '{2{1}, 3}; endmodule",
		"module m; int a [4] = '{2{1}, 2{2}}; endmodule",
		"module m; int a [3] = '{0: 1, 2{2}}; endmodule",
		"module m; int a [3] = '{{2{1}}, 2{2}}; endmodule",
	)
}

func TestBadVirtualInterfaceTypesAreReported(t *testing.T) {
	mustReport(t,
		"package p; typedef virtual; endpackage",
		"package p; typedef virtual ifc; endpackage",
		"package p; typedef virtual ifc #(.W(4) t; endpackage",
		"package p; typedef virtual ifc. t; endpackage",
		"package p; class c; function void f(virtual v); endfunction endclass endpackage",
		"package p; class c; function void f(virtual ifc #(4 v); endfunction endclass endpackage",
		"package p; class c; virtual ifc #(4) ; endclass endpackage",
	)
}

// An expression the parser reads whole past an error, such as "!|(a)" for
// "!(|(a))" (LRM A.8.3), keeps its tree in a declaration, as it does in an
// assignment, so what is inside is still checked; every such error is reported.
func TestDeclarationKeepsARecoveredExpression(t *testing.T) {
	src := "module m; wire w = !|(a & b); logic v = !&a + !!b; s_t q = '{logic [1:0]: 0}; initial j = !|(a); endmodule"
	toks, _ := preprocessor.Preprocess("k.sv", src, nil)
	f, errs := Parse("k.sv", toks)
	if len(errs) != 5 {
		t.Errorf("%d errors, want 5: %v", len(errs), errs)
	}
	want := map[string]string{"w": "! | (a & b)", "v": "! & a + ! ! b", "q": "'{logic [1:0] : 0}"}
	ast.Inspect(f, func(n ast.Node) bool {
		if v, ok := n.(*ast.Variable); ok && want[v.Name] != "" {
			if _, bad := v.InitialExpr.(*ast.BadExpr); bad || v.InitialExpr == nil {
				t.Errorf("%s: initializer lost: %#v", v.Name, v.InitialExpr)
			} else if got := ast.ExprString(v.InitialExpr); got != want[v.Name] {
				t.Errorf("%s: %q, want %q", v.Name, got, want[v.Name])
			}
		}
		return true
	})
}

// A class item qualifier before "pure virtual" (LRM A.1.9 puts "pure
// virtual" first) is reported, though parsed as the prototype it is.
func TestQualifierBeforePureVirtualIsReported(t *testing.T) {
	mustReport(t,
		"virtual class c; protected pure virtual function void f(); endclass",
		"virtual class c; static local pure virtual task t(); endclass",
	)
}

// An attribute before a port connection (LRM A.4.1.1) must be well formed.
func TestBadAttributeOnPortConnectionIsReported(t *testing.T) {
	mustReport(t,
		"module m; leaf u ((* *) .a(x)); endmodule",
		"module m; leaf u ((* a = *) .a(x)); endmodule",
		"module m; leaf u ((* a .a(x)); endmodule",
	)
}

// A transition repetition (LRM A.2.9) needs its closing bracket and a count.
func TestBadTransitionRepetitionIsReported(t *testing.T) {
	mustReport(t,
		"module m; covergroup cg; cp: coverpoint a { bins b = (1 [*5); } endgroup endmodule",
		"module m; covergroup cg; cp: coverpoint a { bins b = (1 [*2:]); } endgroup endmodule",
	)
}

// The clocking event argument of a sampled value function (LRM 16.9.3) must
// be a complete event.
func TestBadClockingEventArgumentIsReported(t *testing.T) {
	mustReport(t,
		"module m; assert property (@(posedge clk) $rose(a, @)); endmodule",
		"module m; assert property (@(posedge clk) $rose(a, @(posedge)); endmodule",
	)
}

// The variable list of "randomize() with (a, b) { ... }" (LRM 18.7) holds
// identifiers only.
func TestBadRandomizeVariableListIsReported(t *testing.T) {
	mustReport(t,
		"module m; initial void'(o.randomize() with (a b) { a == 1; }); endmodule",
		"module m; initial void'(o.randomize() with (a, ) { a == 1; }); endmodule",
		"module m; initial void'(o.randomize() with (a, 1) { a == 1; }); endmodule",
	)
}

// Only local and protected qualify a typedef in a class (LRM 8.18).
func TestBadTypedefQualifierIsReported(t *testing.T) {
	mustReport(t,
		"class c; static typedef int t; endclass",
		"class c; rand typedef int t; endclass",
	)
}

// An anonymous program holds tasks, functions, classes and covergroups only
// (LRM A.1.11), and a pulse control specparam takes one or two limits.
func TestBadAnonymousProgramAndPulseLimits(t *testing.T) {
	mustReport(t,
		"program; int x; endprogram",
		"program; module m; endmodule endprogram",
		"program; task t; endtask",
		"module m; specify specparam PATHPULSE$a$b = (1, 2, 3); endspecify endmodule",
		"module m; specify specparam PATHPULSE$a$b = (1, ); endspecify endmodule",
	)
}

// Each "&&&" in a condition takes an operand (LRM A.6.6).
func TestBadGuardChainIsReported(t *testing.T) {
	mustReport(t,
		"module m; initial if (i matches tagged A .j &&& ) r = 1; endmodule",
		"module m; initial if (i matches tagged A .j &&& j matches ) r = 1; endmodule",
	)
}

// A non-ANSI interface port is declared with the interface name and, after
// a dot, a modport (LRM A.2.1.2); an unfinished one is reported.
func TestBadNonANSIInterfacePortIsReported(t *testing.T) {
	mustReport(t,
		"module n(a); counter_if.mp a; counter_if.mp a; endmodule",
		"module n(a); counter_if.mp ; endmodule",
		"module n(a); counter_if. a; endmodule",
	)
}

// A parameter list after a class scope must close (LRM A.2.2.1).
func TestBadClassScopeOverridesAreReported(t *testing.T) {
	mustReport(t,
		"module m; o #(byte)::i #(bit [3:0] b; endmodule",
		"module m; o #(byte)::i #( ; endmodule",
		"module m; a #(1)::b #(byte::t x; endmodule",
		"module m; a #(1)::b #(::t x; endmodule",
		"module m; a #(1)::b #():: ; endmodule",
	)
}

// An attribute in a port list belongs to a port (LRM A.1.3), and must close.
func TestBadPortAttributeIsReported(t *testing.T) {
	mustReport(t,
		"module m(input a, (* keep *)); endmodule",
		"module m((* keep *)); endmodule",
		"module m(input a, (* keep input b); endmodule",
	)
}

// A based literal needs digits, however it is spaced (LRM 5.7.1).
func TestBadSpacedLiteralIsReported(t *testing.T) {
	mustReport(t,
		"module m; localparam int a = 8 'h ; endmodule",
		"module m; localparam int a = 8 'q 1; endmodule",
	)
}

// A pattern typed by a keyword type must be finished (LRM A.8.4).
func TestBadIntegerAtomPatternIsReported(t *testing.T) {
	mustReport(t,
		"package p; parameter int A = int'{default: ; endpackage",
		"package p; parameter int A = int'{default: 1 endpackage",
	)
}

// A conditional's "matches" predicate takes a pattern and then '?' (LRM
// 11.4.11).
func TestBadMatchesConditionalIsReported(t *testing.T) {
	mustReport(t,
		"module m; assign a = t matches tagged b .* ? 1 ; endmodule",
		"module m; assign a = t matches ? 1 : 0; endmodule",
		"module m; assign a = t matches tagged b .w &&& ? 1 : 0; endmodule",
		"module m; assign a = t matches 5 ? 1 ; endmodule",
		"module m; assign a = t matches 5 &&& ? 1 : 0; endmodule",
		"module m; assign a = t matches 5 &&& u matches ? 1 : 0; endmodule",
		"module m; initial if (t matches 5 ? 1) r = 1; endmodule",
		"module m; assign a = c &&& ? 1 : 0; endmodule",
		"module m; initial if (c &&& ) r = 1; endmodule",
		"module m; assign a = t ? c &&& d : 0; endmodule",
		"module m; assign a = (b ? c &&& d : 0) ? 1 : 2; endmodule",
		"module m; assign a = c &&& t matches 5; endmodule",
		"module m; initial r = c &&& t matches 5; endmodule",
		"module m; assign a = f(c &&& t matches 5); endmodule",
		"module m; initial while (c &&& t matches 5) r = 1; endmodule",
		"module m; initial if (f(c &&& t matches 5)) r = 1; endmodule",
		"module m; assign a = b ? 0 : c &&& t matches 5; endmodule",
		"class k; rand int x; constraint k1 { c &&& d; } endclass",
	)
}

// A constant pattern ends at the '?' of the conditional (LRM 11.4.11, A.6.6).
func TestMatchesConstantConditionalIsAccepted(t *testing.T) {
	mustAccept(t,
		"module m; assign a = t matches 5 ? 1 : 0; endmodule",
		"module m; assign a = t matches 5 &&& g ? 1 : 0; endmodule",
		"module m; initial if (t matches 5 ? 1 : 0) r = 1; endmodule",
		"module m; assign a = t matches 5 &&& u matches 6 ? 1 : 0; endmodule",
		"module m; initial while (t matches 5 ? 0 : 1) r = 1; endmodule",
		"module m; initial if (t matches 5 &&& u matches 6 ? 1 : 0) r = 1; endmodule",
		"module m; initial if (t matches (5 ? 1 : 2)) r = 1; endmodule",
		"module m; assign a = t matches tagged Invalid ? 1 : 0; endmodule",
		"module m; assign a = c &&& t matches 5 ? 1 : 0; endmodule",
		"module m; assign a = c &&& d ? 1 : 0; endmodule",
		"module m; initial if (c &&& d) r = 1; endmodule",
		"module m; initial if (c &&& t matches 5) r = 1; endmodule",
		"module m; initial if (t matches 5 ? 1 : 0 &&& u matches 6) r = 1; endmodule",
		"module m; initial if (t matches 5 ? 1 : 0 &&& c) r = 1; endmodule",
		"module m; initial case (t) matches 5 ? 1 : 2: r = 1; default: r = 0; endcase endmodule",
		"module m; assign a = b ? c &&& d ? 1 : 2 : 0; endmodule",
		"module m; assign a = b ? (c &&& d ? 1 : 2) : 0; endmodule",
		"module m; assign a = b ? f(c &&& d ? 1 : 0) : y; endmodule",
		"module m; assign a = b ? {3'b0, c &&& d ? 1'b1 : 1'b0} : y; endmodule",
		"module m; assign a = t matches 5 ? (c &&& d ? 1 : 2) : 3; endmodule",
		"module m; initial if (t matches 5 &&& (c &&& d ? 1 : 0)) r = 1; endmodule",
		"module m; assign a = b ? 0 : c &&& d ? 1 : 2; endmodule",
		"class k; rand int x; constraint k1 { c &&& d ? x == 1 : x == 2; } endclass",
		"class k; rand int x; constraint k1 { c &&& d ? x == 1 : x == 2 -> x > 0; } endclass",
		"class k; rand int x; constraint k1 { y matches 5 ? x == 1 : x == 2; } endclass",
		"module m; assign a = c -> d &&& e ? 1 : 2; endmodule",
		"module m; initial if (c -> d &&& e) r = 1; endmodule",
		"module m; initial if (c &&& t matches 5) r = 1; endmodule",
		"module m; assign a = b ? x : y &&& c ? 1 : 0; endmodule",
		"module m; assign a = t matches 5 ? 1 : 0 &&& u matches 6 ? 2 : 3; endmodule",
		"module m; initial if (c &&& d &&& t matches 5 &&& e) r = 1; endmodule",
	)
}

// An event or clocked sequence given as an actual argument must be complete
// (LRM 16.8.1, 17.3).
func TestBadEventActualIsReported(t *testing.T) {
	mustReport(t,
		"module m; a1: assert property (p(a, posedge, b)); endmodule",
		"module m; chk u(@(posedge clk a ##1 b); endmodule",
		"module m; chk u(.q(a |-> )); endmodule",
	)
}

// An assertion after an unparenthesised control is its statement; after a
// statement with no ';' it is the next item (LRM 16.3, 9.4).
func TestBadAssertionAfterControlIsReported(t *testing.T) {
	mustReport(t,
		"module m; always @* o = i\n assert property (o); endmodule",
		"module m; always @* assert (o endmodule",
	)
}

// The value after a delay is still needed (LRM 10.4).
func TestBadDelayWithoutValueIsReported(t *testing.T) {
	mustReport(t,
		"module m; initial dat = #1 ; endmodule",
		"module m; initial dat = # 'h1 ; endmodule",
	)
}

// A base with no digits is an error unless a macro supplies them (LRM 5.7.1).
func TestBadBaseWithoutDigitsIsReported(t *testing.T) {
	mustReport(t,
		"module m; localparam int a = 8'h; endmodule",
		"module m; localparam int a = 8'b + 1; endmodule",
	)
}

// An operator that starts an actual argument needs its operand (LRM 16.8.1).
func TestBadPrefixActualIsReported(t *testing.T) {
	mustReport(t,
		"module m; a1: assert property (p(not)); endmodule",
		"module m; a1: assert property (p(##1)); endmodule",
		"module m; chk u(nexttime, b); endmodule",
	)
}

// A based literal has a non-zero size, does not start its digits with an
// underscore, and in decimal holds x, z or ? only alone (LRM 5.7.1).
func TestBadBasedLiteralDigitsAreReported(t *testing.T) {
	mustReport(t,
		"module m; localparam a = 0'b1; endmodule",
		"module m; localparam a = 00'd1; endmodule",
		"module m; localparam a = 4'b_1010; endmodule",
		"module m; localparam a = 'h_f; endmodule",
		"module m; localparam a = 8'd1x; endmodule",
		"module m; localparam a = 8'dx1; endmodule",
		"module m; localparam a = 8'd1?; endmodule",
	)
}

// A port declared in a module body must be in the header's list, except under
// "(.*)", whose ports come from the extern declaration (LRM 23.5).
func TestBodyPortDeclarationNeedsAHeaderEntry(t *testing.T) {
	mustReport(t,
		"module m (a); input a; output b; endmodule",
	)
}

// Class header and member rules of LRM 8.13, 8.18 and 8.26.
func TestClassDeclarationRules(t *testing.T) {
	mustReport(t,
		"class A; endclass class B; endclass class C extends A, B; endclass",
		"class A; local protected int x; endclass",
		"class A; virtual static function void f(); endfunction endclass",
		"interface class I; virtual function void f(); endfunction endclass",
		"interface class I; function void f(); endfunction endclass",
	)
	mustAccept(t,
		"interface class I; pure virtual function void f(); endclass",
		"interface class A; endclass interface class B; endclass interface class C extends A, B; endclass",
		"class A; local int x; protected int y; endclass",
	)
}

// A randcase has at least one weighted item (LRM 18.16).
func TestRandCaseNeedsAnItem(t *testing.T) {
	mustReport(t, "module m; initial randcase endcase endmodule")
	mustAccept(t, "module m; int a; initial randcase 1: a = 1; 2: a = 2; endcase endmodule")
}

// The end label of a sequence or property repeats its name (LRM 16.8, 16.12).
func TestAssertionDeclEndLabels(t *testing.T) {
	mustReport(t,
		"module m (input logic a); sequence s; a; endsequence : t endmodule",
		"module m (input logic a); property p; a; endproperty : q endmodule",
	)
	mustAccept(t, "module m (input logic a); sequence s; a; endsequence : s property p; a; endproperty : p endmodule")
}

// Statement forms of LRM chapter 12 that are not allowed.
func TestProceduralStatementRules(t *testing.T) {
	mustReport(t,
		"module m; int a, b; initial if (a) b = 1; else unique if (b) a = 2; endmodule",
		"module m; int s; initial case (s) endcase endmodule",
		"module m; int r, s; initial case (s) default: r = 0; default: r = 1; endcase endmodule",
		"module m; int a, r; initial casex (a) inside 1: r = 1; endcase endmodule",
	)
	mustAccept(t,
		"module m; int a, r; initial case (a) inside 1: r = 1; default: r = 0; endcase endmodule",
		"module m; int a, b; initial unique if (a) b = 1; else if (b) a = 2; endmodule",
	)
}

// The end label of a covergroup repeats its name (LRM 19.3).
func TestCovergroupEndLabel(t *testing.T) {
	mustReport(t, "module m; covergroup cg; endgroup : other endmodule")
	mustAccept(t, "module m; covergroup cg; endgroup : cg endmodule")
}

// DPI imports and the lone dollar of LRM 35.5 and 20.1.
func TestDPIImportAndSystemNameRules(t *testing.T) {
	mustReport(t, `module m; import "DPI-X" function void f(); endmodule`)
	mustReport(t, `module m; import "DPI-C" pure task t(); endmodule`)
	mustReport(t, `module m; import "DPI-C" pure function void f(); endmodule`)
	mustReport(t, `module m; import "DPI-C" pure function int f(output int a); endmodule`)
	mustReport(t, "module m; initial $; endmodule")
	mustAccept(t, `module m; import "DPI-C" pure function int f(input int a); endmodule`)
	mustAccept(t, `module m; import "DPI-C" context task t(); endmodule`)
}

// always and final take a statement that is not null; initial takes
// statement_or_null (LRM A.6.2).
func TestEmptyAlwaysAndFinal(t *testing.T) {
	mustReport(t,
		"module m; always ; endmodule",
		"module m; always @( * y = a; endmodule",
		"module m; always_comb ; endmodule",
		"module m; final ; endmodule",
	)
	mustAccept(t,
		"module m; initial ; endmodule",
		"module m; always @(a) ; endmodule",
		"module m; always @( *) y = a; endmodule",
		"module m; always @(* ) y = a; endmodule",
		"module m; always_ff @(posedge c) ; endmodule",
		"module m; always begin end endmodule",
		"module m; final begin end endmodule",
	)
}

// A clocking_event has no "@*" or "@(*)" form, though an event_control does
// (LRM A.6.5), so each construct that takes a clocking_event reports one, with
// or without white space between its tokens.
func TestClockingEventHasNoStar(t *testing.T) {
	mustReport(t,
		"module m; clocking cb @(*); endclocking endmodule",
		"module m; clocking cb @( *); endclocking endmodule",
		"module m; default clocking @* ; endclocking endmodule",
		"module m; default clocking @( *); endclocking endmodule",
		"module m; covergroup cg @(*); endgroup endmodule",
		"module m; covergroup cg @( *); endgroup endmodule",
		"module m; property p; @(*) a; endproperty endmodule",
		"module m; property p; @( *) a; endproperty endmodule",
		"module m; sequence s; @( *) a; endsequence endmodule",
		"module m; assert property (@(*) a); endmodule",
		"module m; assert property (@( *) a); endmodule",
		"module m; assert property (@(posedge c) $rose(a, @( *))); endmodule",
		"module m; assert property (@(posedge c) $rose(a, @*)); endmodule",
		"module m; assert property (@(posedge c) $past(a, 1, 1, @*) == a); endmodule",
		"module m; cover sequence (@( *) a); endmodule",
		"module m; assert property (a |-> @(*) b); endmodule",
		"module m; assert property (a |=> @( *) b); endmodule",
		"module m; assert property (a #-# @(*) b); endmodule",
		"module m; assert property (a #=# @( *) b); endmodule",
		"module m; assert property (not @(*) a); endmodule",
		"module m; assert property (a implies @( *) b); endmodule",
		"module m; assert property (if (r) @(*) a else @( *) b); endmodule",
		"module m; assert property (disable iff (r) @(*) a); endmodule",
		"module m; property p; disable iff (r) @( *) a; endproperty endmodule",
		"module m; cover sequence (a ##1 @( *) b); endmodule",
		"module m; assert property (not (@(*) a) and b); endmodule",
		"module m; assert property (nexttime (@( *) a) or b); endmodule",
		"module m; assert property (s_nexttime [2] (@(*) a) or b); endmodule",
		"module m; assert property (a intersect (@(*) b) and d); endmodule",
		"module m; assert property (a within (@( *) b) or d); endmodule",
		"module m; assert property (a throughout (@(*) b) and d); endmodule",
		"module m; assert property (a ##1 (@(*) b) and d); endmodule",
		"module m; assert property (@(posedge c) @(*) a); endmodule",
		"module m; assert property ((@(posedge c) @( *) a) |-> b); endmodule",
		"module m; assert property ((@(posedge c) @(*) a) and b); endmodule",
		"module m; assert property ((((@(*) a)) |-> b)); endmodule",
		"module m; assert property (((((@( *) a))) [*2])); endmodule",
		"module m; assert property (not (@(*) a) |-> b); endmodule",
		"module m; assert property (a until (@( *) b) |-> d); endmodule",
		"module m; cover sequence (disable iff (r) @(*) a); endmodule",
		"module m; sequence s; (@(*) a) and b; endsequence endmodule",
		"module m; sequence s; @(posedge c) @( *) a; endsequence endmodule",
		"module m; assert property (@(posedge c) @(*) a ##1 b |-> d); endmodule",
		"module m; assert property (@(posedge c) @(*) a ##1 b until d); endmodule",
		"module m; assert property (@(posedge c) @( *) a ##1 b iff d); endmodule",
		"module m; assert property (@(posedge c) @(*) a ##1 b implies d); endmodule",
		"module m; assert property (@(posedge c) @( *) a intersect b s_until_with d); endmodule",
		"module m; assert property (@(posedge c) @( *) a intersect b |-> d); endmodule",
		"module m; assert property (@(posedge c) @(*) a within b |=> d); endmodule",
		"module m; assert property (@(posedge c) @(posedge d) @(*) a ##1 b |-> e); endmodule",
		"module m; assert property (@(posedge c) @(*) a ##1 b and c |-> d); endmodule",
		"module m; assert property (((@(*) a ##1 b |-> c))); endmodule",
		"module m; assert property (((@( *) a intersect b |-> c))); endmodule",
		"module m; assert property (not (@(*) a ##1 b |-> c)); endmodule",
		"module m; assert property (a |-> (@(*) a ##1 b |-> c)); endmodule",
		"module m; assert property (@(posedge c) @(*) a #-# b ##1 d |-> e); endmodule",
		"module m; assert property (@(posedge c) @(*) a ##1 b); endmodule",
		"module m; assert property (@(posedge c) @( *) a intersect b); endmodule",
		"module m; property p; @(posedge c) @(*) a intersect b |=> d; endproperty endmodule",
		"module m; assert property (@(posedge c) @(*) a |-> b); endmodule",
		"module m; assert property ((@(*) a |-> b)); endmodule",
		"module m; assert property ((@(*) a |=> b) or d); endmodule",
		"module m; assert property ((@( *) a #-# b)); endmodule",
		"module m; assert property (not (@(*) a |-> b)); endmodule",
		"module m; assert property (a |-> (@( *) a |-> b)); endmodule",
		"module m; assert property ((@(posedge c) @(*) a |-> b) and d); endmodule",
		"module m; assert property (@(posedge c) (@(posedge c) @( *) a |-> b)); endmodule",
		"module m; assert property (@(*) a |-> b); endmodule",
		"module m; assert property (@( *) a #=# b); endmodule",
		"module m; property p; @(posedge c) @(*) a |=> b; endproperty endmodule",
		"module m; cover property (@(posedge c) @( *) a #=# b); endmodule",
		"module m; assert property (a ##1 @(posedge c) @(*) b); endmodule",
		"module m; assert property (a intersect @(posedge c) @( *) b); endmodule",
		"module m; assert property ((@(posedge c) @(*) a) [*2]); endmodule",
		"module m; assert property ((@(posedge c) @( *) a) ##1 b); endmodule",
		"module m; assert property (strong(@(posedge c) @(*) a)); endmodule",
		"module m; assert property (first_match(@(posedge c) @( *) a)); endmodule",
		"module m; assert property (strong(a and @(*) b)); endmodule",
		"module m; assert property (strong((@( *) a) and b)); endmodule",
		"module m; assert property (first_match((@(*) a) or b)); endmodule",
		"module m; assert property (a ##1 (b and @(*) d)); endmodule",
		"module m; assert property (a ##1 ((@(*) b) and d)); endmodule",
		"module m; assert property (a intersect (b or @( *) d)); endmodule",
		"module m; assert property ((a and @(*) b) |-> d); endmodule",
		"module m; assert property (((@(*) a) or b) |-> d); endmodule",
		"module m; assert property (a or @(*) b |-> d); endmodule",
		"module m; assert property ((@(*) a) and b |-> d); endmodule",
		"module m; assert property ((a and @( *) b) [*2]); endmodule",
		"module m; assert property (weak(a or @(*) b)); endmodule",
		"module m; property p; strong(a or @(*) b); endproperty endmodule",
		"module m; property p; @(posedge c) @(*) a; endproperty endmodule",
		"module m; assert property (a until @(*) b); endmodule",
		"module m; assert property (a s_until @( *) b); endmodule",
		"module m; assert property (a until_with @(*) b); endmodule",
		"module m; assert property (a s_until_with @( *) b); endmodule",
		"module m; assert property (a iff @(*) b); endmodule",
		"module m; assert property (nexttime @(*) b); endmodule",
		"module m; assert property (nexttime [2] @( *) b); endmodule",
		"module m; assert property (s_nexttime @(*) b); endmodule",
		"module m; assert property (always @(*) b); endmodule",
		"module m; assert property (always [1:2] @( *) b); endmodule",
		"module m; assert property (s_always [1:2] @(*) b); endmodule",
		"module m; assert property (eventually [1:2] @(*) b); endmodule",
		"module m; assert property (s_eventually @( *) b); endmodule",
		"module m; assert property (accept_on (r) @(*) b); endmodule",
		"module m; assert property (reject_on (r) @( *) b); endmodule",
		"module m; assert property (sync_accept_on (r) @(*) b); endmodule",
		"module m; assert property (sync_reject_on (r) @( *) b); endmodule",
		"module m; assert property (case (r) 1: @(*) a; default: b; endcase); endmodule",
		"module m; assert property (case (r) 1: a; default: @( *) b; endcase); endmodule",
		"module m; assert property (a |-> (@(*) b)); endmodule",
		"module m; assert property (a |-> (if (r) @( *) b else @(*) a)); endmodule",
		"module m; assert property (a intersect @(*) b); endmodule",
		"module m; assert property (a within @( *) b); endmodule",
		"module m; assert property (r throughout @(*) b); endmodule",
		"module m; assert property (first_match(@(*) a)); endmodule",
		"module m; assert property (strong(@( *) a)); endmodule",
		"module m; assert property (weak(@(*) a)); endmodule",
		"module m; assert property ((@(*) a)[*2]); endmodule",
		"module m; assert property ((@(*) a, r = 1)); endmodule",
		"module m; property p; a ##1 @(*) b; endproperty endmodule",
	)
	mustAccept(t,
		"module m; clocking cb @(posedge c); endclocking endmodule",
		"module m; covergroup cg @(posedge c); endgroup endmodule",
		"module m; property p; @(posedge c) a; endproperty endmodule",
		"module m; assert property (a |-> @(posedge c) b); endmodule",
		"module m; assert property (disable iff (r) @(posedge c) a); endmodule",
		"module m; assert property (a until @(posedge c) b); endmodule",
		"module m; assert property (a s_until_with @(posedge c) b); endmodule",
		"module m; assert property (a iff @(posedge c) b); endmodule",
		"module m; assert property (nexttime [2] @(posedge c) b); endmodule",
		"module m; assert property (always [1:2] @(posedge c) b); endmodule",
		"module m; assert property (accept_on (r) @(posedge c) b); endmodule",
		"module m; assert property (case (r) 1: @(posedge c) a; default: @(posedge c) b; endcase); endmodule",
		"module m; assert property (a |-> (@(posedge c) b)); endmodule",
		"module m; assert property (a intersect @(posedge c) b); endmodule",
		"module m; assert property (a within @(posedge c) b); endmodule",
		"module m; assert property (r throughout @(posedge c) b); endmodule",
		"module m; assert property (first_match(@(posedge c) a)); endmodule",
		"module m; assert property (strong(@(posedge c) a)); endmodule",
		"module m; assert property ((@(posedge c) a)[*2]); endmodule",
		"module m; assert property ((@(posedge c) a, r = 1)); endmodule",
		"module m; assert property (a and @(*) b); endmodule", // and/or: left to sema
		"module m; assert property (@(posedge c) @(posedge d) a ##1 b |-> e); endmodule",
		"module m; assert property (((@(posedge c) a intersect b |-> c))); endmodule",
		"module m; assert property (not (@(posedge c) a ##1 b |-> c)); endmodule",
		"module m; assert property (@(posedge c) a within b |=> d); endmodule",
		"module m; assert property (@(posedge c) @(posedge d) a |-> b); endmodule",
		"module m; assert property ((@(posedge c) a |=> b) or d); endmodule",
		"module m; assert property (not (@(posedge c) a |-> b)); endmodule",
		"module m; assert property (a |-> (@(posedge c) a |-> b)); endmodule",
		"module m; assert property (a ##1 @(posedge c) @(posedge d) b); endmodule",
		"module m; assert property (strong(a and @(posedge c) b)); endmodule",
		"module m; assert property (strong((@(posedge c) a) and b)); endmodule",
		"module m; assert property (first_match((@(posedge c) a) or b)); endmodule",
		"module m; assert property (a ##1 (b and @(posedge c) d)); endmodule",
		"module m; assert property ((a and @(posedge c) b) |-> d); endmodule",
		"module m; assert property ((a and @(posedge c) b) [*2]); endmodule",
		"module m; assert property (a or @(posedge c) b |-> d); endmodule",
		"module m; assert property (strong(a and b)); endmodule",
		"module m; assert property (a ##1 (b and d)); endmodule",
		"module m; assert property (not (@(posedge c) a) and b); endmodule",
		"module m; assert property (a intersect (@(posedge c) b) and d); endmodule",
		"module m; assert property (a ##1 (@(posedge c) b) or d); endmodule",
		"module m; assert property (@(posedge c) @(posedge d) a); endmodule",
		"module m; assert property ((((@(posedge c) a)) |-> b)); endmodule",
		"module m; assert property (((((@(posedge c) a))) [*2])); endmodule",
		"module m; assert property (not (@(posedge c) a) |-> b); endmodule",
		"module m; assert property (a |-> ((@(*) b)) and d); endmodule",
		"module m; assert property (a |-> (@(*) b) and d); endmodule",
		"module m; assert property (always (@(*) a) and b); endmodule",
		"module m; assert property (a until (@(*) b) and d); endmodule",
		"module m; assert property (if (r) (@(*) a) and b); endmodule",
		"module m; assert property ((@(*) a) and b); endmodule",
		"module m; always @(*) y = a; endmodule",
		"module m; always @( *) y = a; endmodule",
		"module m; initial begin y = @(*) a; end endmodule",
	)
}

// A let declaration is a block item (LRM 11.12, Annex A.2.8); its broken forms
// are still reported.
func TestLetInABlock(t *testing.T) {
	mustAccept(t,
		"module m; initial begin let a(x) = 1 + x; $display(a(1)); end endmodule",
		"module m; function int f(int x); let t(y) = y + y; return t(x); endfunction endmodule",
		"module m; task t; let k = 1; $display(k); endtask endmodule",
		"module m; initial begin : b let k = 1; let j = 2; $display(k + j); end endmodule",
	)
	mustReport(t,
		"module m; initial begin let a(x) 1 + x; end endmodule",
		"module m; initial begin let ; end endmodule",
		"module m; initial begin $display(1); let k = 1; end endmodule",
	)
}

// "const ref" is a tf_port_direction, so a body may declare such an argument
// (LRM 13.5.2, Annex A.2.7); a malformed one is still reported.
func TestConstRefInASubroutineBody(t *testing.T) {
	mustAccept(t,
		"module m; function void f; const ref int a; endfunction endmodule",
		"module m; task t; const ref int a, b; endtask endmodule",
		"module m; function void f; const ref int a; $display(a); endfunction endmodule",
	)
	mustReport(t,
		"module m; function void f; const ref int ; endfunction endmodule",
		"module m; function void f; $display(1); const ref int a; endfunction endmodule",
	)
}

// A prototype may leave an argument's name out, and nothing else may (LRM
// Annex A.2.7 footnote 28).
func TestUnnamedArgumentOnlyInAPrototype(t *testing.T) {
	mustAccept(t,
		"class C; extern function void f(logic); endclass",
		"class C; extern function void f(logic, logic [3:0], ref byte); endclass",
		"class C; extern task t(input int, output logic [7:0]); endclass",
		"virtual class C; pure virtual function int g(int, string); endclass",
		`import "DPI-C" function int d(int, input logic [3:0]);`,
		"class C; extern function void f(foo_t); endclass",
		`import "DPI-C" function void f(input, output logic [3:0]);`,
	)
	mustReport(t,
		"module m; function void f(logic); endfunction endmodule",
		"module m; task t(input int); endtask endmodule",
		"class C; function void f(logic); endfunction endclass",
		"class C; extern function void f(logic,); endclass",
		"class C; extern function void f(, logic); endclass",
	)
}

// A for initialisation may declare a variable of an enum, struct or union type
// (LRM 12.7.1, Annex A.6.8 for_variable_declaration).
func TestForInitialisationDeclaresAnAggregateType(t *testing.T) {
	mustAccept(t,
		"module m; initial for (enum {A, B} f = A; f != B; f = B) ; endmodule",
		"module m; initial for (var enum {A, B} f = A, g = B; f != g; f = g) ; endmodule",
		"module m; initial for (struct packed {bit a; bit b;} s = 2'b01, t = 2'b10; s != t; s = t) ; endmodule",
		"module m; initial for (union packed {bit [1:0] a; bit [1:0] b;} u = '0; u != 1; u = 1) ; endmodule",
		"module m; initial for (enum {A, B} f = A, int i = 0; f != B; f = B) ; endmodule",
	)
	mustReport(t,
		"module m; initial for (enum {A, B} f = A f != B; f = B) ; endmodule",
		"module m; initial for (enum {A, B} f = A; f != B f = B) ; endmodule",
		"module m; initial for (enum {A, B} f = A; f != B; f = B ; endmodule",
		"module m; initial for (enum {A, B} ; ;) ; endmodule",
	)
}

// Every variable a for initialisation declares has "= expression" (LRM 12.7.1,
// Annex A.6.8).
func TestForDeclarationNeedsAValue(t *testing.T) {
	mustAccept(t,
		"module m; initial for (int i = 0, j = 1; i < j; i++) ; endmodule",
		"module m; initial for (int i = 0, bit c = 1; i < 1; i++) ; endmodule",
		"module m; initial for (var int i = 0; i < 1; i++) ; endmodule",
		"module m; initial for (i = 0, j = 1; i < j; i++) ; endmodule",
		"module m; initial for (; i < 1; i++) ; endmodule",
	)
	mustReport(t,
		"module m; initial for (int i; i < 1; i++) ; endmodule",
		"module m; initial for (int i = 0, j; i < 1; i++) ; endmodule",
		"module m; initial for (int i = 0, bit c; i < 1; i++) ; endmodule",
		"module m; initial for (var int i; i < 1; i++) ; endmodule",
		"module m; initial for (enum {A, B} f; f != B; f = B) ; endmodule",
		"module m; initial for (struct packed {bit a;} x; x != 1; x = 1) ; endmodule",
	)
}

// The missing value is reported at the name, not at the ";" that ends the
// initialisation, and a "=" with no expression after it is reported once.
func TestForDeclarationWithoutAValueIsReportedAtTheName(t *testing.T) {
	_, errs := parseStmtSrc("for (int i\n, j = 0,\n k\n; i < 1; i++) ;")
	var lines []int
	for _, e := range errs {
		lines = append(lines, e.Line)
	}
	if len(errs) != 2 || lines[0] != 0 || lines[1] != 2 {
		t.Errorf("want errors at the lines of i and k (0 and 2), got lines %v: %v", lines, errs)
	}
	if _, errs := parseStmtSrc("for (int i = ; i < 1; i++) ;"); len(errs) != 1 {
		t.Errorf("a missing expression after = should be one error, got %v", errs)
	}
}

// "var" may follow "ref static" and may stand alone for an inherited direction
// (LRM Annex A.2.7 tf_port_item), and still needs a name outside a prototype.
func TestVarAfterRefStaticArgument(t *testing.T) {
	mustAccept(t,
		"module m; function automatic void f(ref static var int x); endfunction endmodule",
		"module m; function automatic void f(ref static bit a, var r); endfunction endmodule",
		"module m; function automatic void f(var int x, input var y); endfunction endmodule",
		"module m; task automatic t(const ref static var int x, var y); endtask endmodule",
		"class C; extern function void f(ref static var logic); endclass",
		"class C; extern function void f(var logic, var int); endclass",
		"class C; extern function int f(var); extern function int k(var, var); extern function int l(int a, var); endclass",
		"class C; extern function int j(var [3:0]); extern function int q(ref static var); extern function int r(var signed); endclass",
	)
	mustReport(t,
		"module m; function automatic void f(ref static var); endfunction endmodule",
		"module m; function automatic void f(var); endfunction endmodule",
		"module m; function automatic void f(ref static var var int x); endfunction endmodule",
		"module m; function automatic void f(ref var static int x); endfunction endmodule",
	)
}

// A generate block may be named before its begin (LRM 27.5, Annex A.4.1.3).
func TestLabelBeforeBeginInAGenerateBranch(t *testing.T) {
	mustAccept(t,
		"module m; case (1) 1: a: begin end 2: b: begin end default: c: begin end endcase endmodule",
		"module m; if (1) a: begin end else b: begin end endmodule",
		"module m; for (genvar i = 0; i < 2; i++) a: begin end endmodule",
	)
	mustReport(t,
		"module m; if (1) a: begin end : b endmodule",
		"module m; if (1) a: begin endmodule",
		"module m; case (1) 1: a: endcase endmodule",
		"module m; if (1) a: endmodule",
	)
}

// The ':' that ends the values of a case generate item is the first that is not
// in brackets and not of a "?:" (LRM 27.5, 11.4.11).
func TestConditionalInACaseGenerateItem(t *testing.T) {
	values := []string{
		"(P ? 2 : 3)", "P ? 2 : 3", "P ? (Q ? 1 : 2) : (Q ? 3 : 4)", "P ? Q ? 1 : 2 : 3", "((P) ? (Q ? 1 : 2) : 3), 4",
		"{P ? 2'b1 : 2'b0}, {2{P ? 1'b1 : 1'b0}}", "A[P ? 1 : 0]", "A[3:0]", "A[(P ? 3 : 2):0], A[1+:2]",
		"f(P ? 1 : 2)", "P ? A[3:0] : A[7:4]", "(P ? A[3:0] : A[7:4])",
	}
	for _, v := range values {
		mustAccept(t, "module m; case (P) "+v+": ; default: ; endcase endmodule", "module m; case (P) 0, "+v+": a: begin end "+v+": ; endcase endmodule")
	}
	for _, v := range []string{
		"(P ? 2 : 3)", "(P ? 2 : 3) assign a = b", "(P ? 2 : 3", "(P ? 2 : 3:", "(P ? 2): ", "(P ? ):", "P ? 2:", "P ? 2 : 3",
		"P ? (2 : 3):", "(P ? 2 : 3),:", "(P ? 2 : 3)):", "{P ? 2 : 3:", "A[P ? 1 : 0:", "(P ? 2 : 3) begin end", "(P ? 2 : 3): assign a = b",
	} {
		src := "module m; case (P)\n" + v + ";\ndefault: ; endcase\nlogic zz_y;\nendmodule"
		if v == "(P ? 2 : 3): assign a = b" || v == "(P ? 2 : 3) begin end" {
			src = strings.Replace(src, ";\ndefault", "\ndefault", 1)
		}
		mustReport(t, src)
		if !declares(src+"\nmodule zz_after;\n  logic zz_x;\nendmodule\n", false) {
			t.Errorf("the next module was lost after: %s", src)
		}
	}
}

// An unclosed modport list, or a specify block holding something it cannot
// read, stops where the unit does, so the module after it is still found
// (parser/recovery_test.go counts this over the grammar cases).
func TestUnfinishedModportAndSpecifyDoNotTakeTheNextModule(t *testing.T) {
	for _, src := range []string{
		"module m; if (1) a: modport m ( begin end endmodule",
		"module m; modport m ( wire x; endmodule",
		"module m; if (1) specify begin end endmodule",
		"module m; specify begin end endmodule",
	} {
		if !declares(src+"\nmodule zz_after;\n  logic zz_x;\nendmodule\n", false) {
			t.Errorf("the next module was lost after: %s", src)
		}
	}
}

// A drive strength and a vectored or scalared qualifier may sit between a net
// type and its data type (LRM 6.7), and each is still checked.
func TestNetQualifierBeforeTheDataType(t *testing.T) {
	mustAccept(t,
		"module m; wire scalared logic [3:0] a; endmodule",
		"module m; wire vectored logic [3:0] a, b; endmodule",
		"module m; wire (strong0, pull1) logic [1:0] a = 1; endmodule",
		"module m; wire (strong0, pull1) scalared logic [1:0] a; endmodule",
		"module m; trireg (small) vectored logic [3:0] a; endmodule",
		"module m; tri1 scalared [15:0] a; endmodule",
		"module m; wire (strong0, pull1) a; endmodule",
		"module m; wire scalared signed [1:0] a; endmodule",
		"module m; wire signed [1:0] #3 a; endmodule",
		"module m; wire logic [1:0] #3 a; endmodule",
		"module m; interconnect [1:0] #3 a; endmodule",
	)
	mustReport(t,
		"module m; wire vectored scalared logic [3:0] a; endmodule",
		// net_declaration fixes the order: strength, qualifier, data type, delay.
		"module m; wire logic scalared [1:0] a; endmodule",
		"module m; wire logic #3 [1:0] a; endmodule",
		"module m; wire logic [1:0] scalared a; endmodule",
		"module m; wire signed scalared [1:0] a; endmodule",
		"module m; wire scalared (strong0, pull1) [1:0] a; endmodule",
		"module m; wire #3 [1:0] a; endmodule",
		"module m; wire [1:0] signed a; endmodule",
		"module m; wire logic #3 #4 a; endmodule",
		"module m; wire scalared; endmodule",
		"module m; wire (strong0, pull1) logic [1:0] a endmodule",
		"module m; wire (strong0, ) logic [1:0] a; endmodule",
	)
}

// A boolean term of a sequence is an expression_or_dist (LRM 16.7, Annex
// A.2.10); a malformed dist is still reported.
func TestDistInAnAssertion(t *testing.T) {
	mustAccept(t,
		"module m; assume property (@(posedge c) r dist {0 := 40, 1 := 60}); endmodule",
		"module m; assert property (@(posedge c) a dist {[0:3] :/ 2, 7 := 1} |-> b); endmodule",
		"module m; cover property (@(posedge c) b ##1 a dist {1, 2}); endmodule",
		"module m; sequence s; a dist {1} throughout b ##1 b; endsequence endmodule",
		"module m; property p; @(posedge c) disable iff (r) a dist {3 := 1} ##1 b; endproperty endmodule",
	)
	mustReport(t,
		"module m; assume property (@(posedge c) r dist 1); endmodule",
		"module m; assume property (@(posedge c) r dist {0 := 40, ); endmodule",
		"module m; assume property (@(posedge c) r dist {0 := }); endmodule",
	)
}

// A block has one name: a label before a begin or fork and a name after it are
// illegal together (LRM 9.3.4), in a procedural and in a generate block.
func TestBlockHasOneName(t *testing.T) {
	mustAccept(t,
		"module m; initial a: begin end endmodule",
		"module m; initial a: begin end : a endmodule",
		"module m; initial begin : a end endmodule",
		"module m; initial a: fork join endmodule",
		"module m; if (1) a: begin end endmodule",
		"module m; if (1) begin : a end endmodule",
	)
	mustReport(t,
		"module m; initial a: begin : b end endmodule",
		"module m; initial begin a: fork : b join end endmodule",
		"module m; if (1) a: begin : b end endmodule",
		"module m; case (1) 1: a: begin : b end endcase endmodule",
		"module m; for (genvar i = 0; i < 2; i++) a: begin : b end endmodule",
	)
}

// "primitive p(.*);" takes its ports from the declarations in its body (LRM
// A.5.1); an unfinished or misplaced one is still reported.
func TestUDPWildcardPortList(t *testing.T) {
	mustAccept(t,
		"extern primitive p(o, a); primitive p(.*); output o; input a; table 0 : 1; endtable endprimitive",
		"extern primitive p(q, d, c); primitive p(.*); output reg q; input d, c; table ? (01) : ? : 1; endtable endprimitive : p",
	)
	mustReport(t,
		"primitive p(.* ; output o; input a; table 0 : 1; endtable endprimitive",
		"primitive p(.*) output o; input a; table 0 : 1; endtable endprimitive",
		"primitive p(.*); output o; input a; endprimitive",
		"primitive p(.*, a); output o; input a; table 0 : 1; endtable endprimitive",
	)
}

// A non-ANSI port may be declared ref, with a data type or var (LRM A.2.1.2,
// ref_declaration); it has no implicit type, and the rest of the form is still
// checked.
func TestNonANSIRefPortDeclaration(t *testing.T) {
	mustAccept(t,
		"module m(a); ref logic [3:0] a; endmodule",
		"module m(a, b); ref var a; ref int b; endmodule",
		"module m(a, b); ref var logic a, b; endmodule",
		"module m(a); ref logic a[2]; endmodule",
	)
	mustReport(t,
		"module m(a); ref a; endmodule",
		"module m(a); ref [3:0] a; endmodule",
		"module m(a); ref logic a endmodule",
		"module m(a); ref input logic a; endmodule",
		"module m(a); ref logic a; ref logic a; endmodule",
	)
}

// The header of an extern module may import packages (LRM 23.5, A.1.2); the
// import ends with its semicolon.
func TestExternHeaderPackageImport(t *testing.T) {
	mustAccept(t,
		"extern module m import p::*; (input a);",
		"extern module m import p::*; import q::x; #(parameter int W = 1) (input a);",
		"extern interface i import p::*; (input a);",
	)
	mustReport(t,
		"extern module m import p::* (input a);",
		"extern module m import ; (input a);",
	)
}

// A package import in a header is followed by a parameter port list or a port
// list (LRM 26.4, footnote 1 of module_ansi_header).
func TestHeaderImportNeedsAList(t *testing.T) {
	mustAccept(t,
		"module m import p::*; (input a); endmodule",
		"module m import p::*; #(parameter W = 1) (input a); endmodule",
		"module m import p::*; #(); endmodule",
		"module m import p::*; (); endmodule",
		"interface i import p::*; (input a); endinterface",
		"extern module m import p::*; #(parameter W = 1);",
	)
	mustReport(t,
		"module m import p::*; endmodule",
		"interface i import p::*; endinterface",
		"program p import q::*; endprogram",
		"extern module m import p::*;",
	)
}

// A net of a user-defined net type takes a delay (LRM 6.7, net_declaration:
// nettype_identifier [ delay_control ] list_of_net_decl_assignments); a strength
// before the names still has no declaration to belong to.
func TestDelayOnANettypeDeclaration(t *testing.T) {
	mustAccept(t,
		"module m; nettype real rn; rn #3 a; endmodule",
		"module m; nettype real rn; rn #3 a, b; endmodule",
		"module m; nettype real rn; rn #1.5 a = 0.0; endmodule",
		"module m; nettype real rn; rn a; endmodule",
		"module m; nettype real rn; rn #(1:2:3) a, b; endmodule",
		"module m; nettype real rn; rn #(2) a; endmodule",
		"module m; interconnect #3 a; endmodule",
	)
	mustReport(t,
		"module m; interconnect #(3) a; endmodule",
		"module m; interconnect [1:0] #(1, 2) a; endmodule",
		"module m; nettype real rn; rn (strong0, pull1) a; endmodule",
		"module m; nettype real rn; rn #3 ; endmodule",
		"module m; nettype real rn; rn #3 a b; endmodule",
	)
}

// A sequence or property actual argument may be an event_expression (LRM
// 16.8.1, A.6.5): terms joined by "or" or ",", the first of which need not be
// an edge. An edge term is no operand of a property or sequence body.
func TestEventExpressionAsSequenceArgument(t *testing.T) {
	pre := "sequence s(ev); @(ev) 1; endsequence module m(input clk, a, b); "
	mustAccept(t,
		pre+"cover property (s(posedge clk)); endmodule",
		pre+"cover property (s(((a iff b) or negedge clk))); endmodule",
		pre+"cover property (s(a or negedge clk)); endmodule",
		pre+"cover property (s(posedge clk or (a iff b))); endmodule",
		pre+"cover property (s((posedge clk iff a or edge clk, a iff b, negedge clk))); endmodule",
		pre+"cover property (s((a iff b, negedge clk))); endmodule",
		pre+"cover property (s(a ##1 b)); endmodule",
	)
	mustReport(t,
		"module m(input clk, a); property p; a or negedge clk; endproperty endmodule",
		"module m(input clk, a); sequence q; a or posedge clk; endsequence endmodule",
		pre+"cover property (s((a, negedge))); endmodule",
		pre+"cover property (s((posedge clk or ))); endmodule",
	)
}

// The action block of a concurrent assertion may hold an immediate assertion,
// but no concurrent one (LRM 16.14.1).
func TestImmediateAssertionInAnActionBlock(t *testing.T) {
	mustAccept(t,
		"module m(input clk, a); assert property (@(posedge clk) a) assert (a); else assert (!a); endmodule",
		"module m(input clk, a); cover property (@(posedge clk) a) assert (a); endmodule",
		"module m(input clk, a); assume property (@(posedge clk) a) assert #0 (a); endmodule",
		"module m(input clk, a); always @(posedge clk) assert property (a) assert (a); endmodule",
		"module m(input clk, a); cover property (@(posedge clk) a) begin assert (a); end endmodule",
	)
	mustReport(t,
		"module m(input clk, a); assert property (a) assert property (a); endmodule",
		"module m(input clk, a); assert property (a)\n assert property (a); endmodule",
		"module m(input clk, a); restrict property (a) assert (a); endmodule",
	)
}

// A name after a type parameter continues its list_of_type_assignments (LRM
// 6.20.1), so it is a type parameter; a malformed continuation is reported.
func TestTypeParameterListContinuation(t *testing.T) {
	mustAccept(t,
		"module m #(type T = int, U = real) (); endmodule",
		"module m #(parameter int N = 1, type T = int, U = int) (); endmodule",
		"module m #(localparam type T = int, U = T) (); endmodule",
		"module m; parameter type T = int, U = real; localparam type V = int, W = bit; endmodule",
	)
	mustReport(t,
		"module m #(type T = int, U = ) (); endmodule",
		"module m #(type T = int, 5) (); endmodule",
		"module m #(type T = int, U = int V) (); endmodule",
		"module m; parameter type T = int, ; endmodule",
	)
}

// A type parameter's default may stand on the line after its "=" (LRM A.2.1.1
// type_assignment); a declaration there, or a type that does not end the
// assignment, is still reported.
func TestTypeDefaultOnTheNextLine(t *testing.T) {
	mustAccept(t,
		"module m;\n localparam type T =\n logic [7:0];\n parameter type U =\n int unsigned;\nendmodule",
		"module m;\n localparam type T = int, U =\n bit signed [1:0] [3:0], V =\n byte;\nendmodule",
		"module m #(parameter type T =\n int unsigned) ();\n parameter type U =\n logic;\nendmodule",
		"class c;\n localparam type T =\n shortint unsigned;\nendclass",
		"module m;\n int x, y;\n initial x =\n int'(y);\nendmodule",
	)
	mustReport(t,
		"module m;\n localparam type T =\n int x;\nendmodule",
		"module m;\n localparam type T =\n int unsigned x;\nendmodule",
		"module m;\n localparam type T =\n logic [7:0] x;\nendmodule",
		"module m;\n localparam type T =\n logic [7:0]\nendmodule",
		"module m;\n localparam type T =\n logic [7:;\nendmodule",
		"module m;\n localparam type T =\n int unsigned unsigned;\nendmodule",
		"module m;\n localparam type T =\n int, ;\nendmodule",
		"module m;\n localparam type T =\n int\n int y;\nendmodule",
	)
}

// A name after a value parameter continues its list_of_param_assignments (LRM
// 6.20.1, A.2.1.1), so it takes the type and the localparam keyword; a
// malformed continuation is reported.
func TestValueParameterListContinuation(t *testing.T) {
	mustAccept(t,
		"module m #(int A = 1, B = 2) (); endmodule",
		"module m #(parameter A = 1, B = 2) (); endmodule",
		"module m #(parameter int A = 1, parameter B = 2) (); endmodule",
		"module m #(localparam int A = 1, B = A) (); endmodule",
		"module m #(parameter logic [7:0] A = 1, B = 2, int C = 3) (); endmodule",
		"module m #(localparam int A = 1, int C = 3, type T = int, parameter D = 1) (); endmodule",
	)
	mustReport(t,
		"module m #(int A = 1, B = ) (); endmodule",
		"module m #(int A = 1, B = 2 C) (); endmodule",
		"module m #(localparam int A = 1, 5) (); endmodule",
		"module m #(int A = 1, ) (); endmodule",
	)
}

// An escaped identifier is the simple identifier of the same characters (LRM
// 5.6.1), so an end label or a non-ANSI port declaration matches it whichever
// is escaped; a different name, escaped or not, is still reported.
func TestEscapedIdentifierMatches(t *testing.T) {
	mustAccept(t,
		"module \\m ; endmodule : m",
		"module m; endmodule : \\m ",
		"module m; initial begin : \\b end : b endmodule",
		"module m; initial fork : b join : \\b endmodule",
		"class \\C ; endclass : C",
		"function int f(); return 1; endfunction : \\f ",
		"module m(\\a , b); input a; output \\b ; endmodule",
	)
	mustReport(t,
		"module \\m ; endmodule : n",
		"module m; endmodule : \\n ",
		"module m; initial begin : \\b end : c endmodule",
		"module m; initial begin : b end : \\b2 endmodule",
		"module \\m+ ; endmodule : m",
		"module m(\\a ); input b; endmodule",
		"module m(a); input \\b ; endmodule",
		"module m(\\a , a); input a; input \\a ; endmodule",
	)
}

// Only a list of port names may leave an entry empty (LRM 23.2.2.1): a list of
// declarations may not (LRM 23.2.2.2), and nothing else stands between the commas.
func TestNullPorts(t *testing.T) {
	mustReport(t,
		"module m(input a, ); endmodule",
		"module m(, input a); endmodule",
		"module m(input a, , output b); endmodule",
		"module m(, ; endmodule",
		"module m(, (* x *) ); endmodule",
		"module m(, .); endmodule",
		"module m(, .(a)); input a; endmodule",
	)
	mustAccept(t, "module m(,); endmodule", "module m(a, ); input a; endmodule", "module m(, .a()); endmodule")
	for src, want := range map[string][]int{
		"module m; endmodule":              nil,
		"module m(); endmodule":            nil,
		"module m(,); endmodule":           {0, 1},
		"module m(a,,b,); endmodule":       {1, 3},
		"program m(,,); endprogram":        {0, 1, 2},
		"interface m(.a(),); endinterface": {1},
		"module m(input a, ); endmodule":   nil, // an error, not a port
	} {
		f, _ := parseSource("n.sv", src)
		c, ok := f.(*ast.File).Decls[0].(*ast.Container)
		if !ok || !slices.Equal(c.NullPorts, want) {
			t.Errorf("%s: want null ports %v, got %+v", src, want, c)
		}
	}
}

// Only a bind_target_instance is a hierarchical name (LRM 23.11, Syntax 23-9).
func TestBindTargetScopeIsAName(t *testing.T) {
	mustReport(t,
		"bind top.a : top.a chk u();",
		"bind a[0] : top.a chk u();",
		"module m; bind top.a[1] : b chk u(); endmodule",
		"bind $root.top : top chk u();",
		// One that is not complete is never dropped without a word.
		"bind ;", "bind $root chk u();", "bind $root. ;", "bind top. ;", "bind m ;", "bind m : ;", "bind m : a, ;", "bind m : a, chk;",
		"bind m chk;", "bind m chk u;", "bind m : a chk u;", "bind m assign x = 1;", "bind m chk u = 1;", "module m; bind n endmodule",
	)
	mustAccept(t,
		"bind m : top.a, top.b[1].c chk u();",
		"bind top.a[1] chk u();",
		"bind $root.top.a chk u();",
		"bind \\m.n : top.a chk u();",
	)
}

// White space between the tokens of a bind target says nothing (LRM 5.3), but for that
// which ends an escaped identifier (LRM 5.6.1).
func TestBindTargetHasOneSpelling(t *testing.T) {
	src := "bind m : top . x [ 0 ], $root.\n top.\\a.b [1].c, \\d .e, x[N + 1] chk u();"
	toks, _ := preprocessor.Preprocess("t.sv", src, nil)
	f, errs := Parse("t.sv", toks)
	if len(errs) != 0 || len(f.Decls) != 1 {
		t.Fatalf("got %v, errors %v", f.Decls, errs)
	}
	want := []string{"top.x[0]", "$root.top.\\a.b [1].c", "\\d .e", "x[N+1]"}
	if b, ok := f.Decls[0].(*ast.Bind); !ok || !slices.Equal(b.Instances, want) {
		t.Errorf("got %q, want %q", f.Decls[0].(*ast.Bind).Instances, want)
	}
}

func TestCallTypeArgumentsAndCasts(t *testing.T) {
	mustAccept(t,
		"module m(input wire logic n); localparam B=$bits(n); wire logic #1 q; endmodule",
		"module m(input logic a,\nwire logic n); localparam B=$bits(logic);\nwire logic #(1,2,3) q; endmodule",
		"module m; localparam B = $bits(int), C = $bits(logic signed [7:0]); endmodule",
		"module m; initial for (int i = 0; i < $bits(int); i++) ; endmodule",
		"module m; localparam B = $shortrealtobits(shortreal'(1)), C = f(1, int'(2)); endmodule",
	)
	mustReport(t,
		"module m; localparam B = $shortrealtobits( int sentinel; endmodule",
		"module m; localparam B=$bits( wire logic n; int q; endmodule",
		"module m; localparam B=$bits(\nwire logic #1 n; int q; endmodule",
		"module m; localparam B = $bits(int sentinel); endmodule",
		"module m; localparam B = f(1, int'()); endmodule",
	)
}

// LRM 6.7.1 forbids adjacent net type and reg keywords, even when the
// declaration has multiple names or the tokens come from a macro.
func TestNetKeywordBeforeReg(t *testing.T) {
	for _, net := range strings.Fields("supply0 supply1 tri triand trior trireg tri0 tri1 uwire wire wand wor") {
		for _, src := range []string{
			"module m; " + net + " reg a, b; endmodule",
			"module m(inout " + net + " reg a, b); endmodule",
			"module m(a, b); inout " + net + " reg a, b; endmodule",
			"`define NET " + net + " reg\nmodule m; `NET n; endmodule",
		} {
			if _, errs := parseSrc(t, src); len(errs) != 1 || errs[0].Clause != "6.7.1" {
				t.Errorf("%s: expected one 6.7.1 error, got %+v", src, errs)
			}
		}
	}
	mustAccept(t,
		"module m(output reg a, input wire logic b); reg x; endmodule",
		"module m; typedef reg r_t; wire r_t a; endmodule",
		"module m; wire (strong1,strong0) reg n = 1; tri vectored reg [3:0] v; endmodule",
	)
}

func TestNetRegRetainsDeclarations(t *testing.T) {
	f, errs := parseSrc(t, "module m; wire reg #2 n; int q; endmodule")
	if len(errs) != 1 || errs[0].Clause != "6.7.1" || errs[0].Character != 15 {
		t.Fatalf("expected one 6.7.1 error at reg, got %+v", errs)
	}
	body := f.Decls[0].(*ast.Container).Body
	if len(body) != 2 {
		t.Fatalf("expected both declarations, got %+v", body)
	}
	n, q := body[0].(*ast.Variable), body[1].(*ast.Variable)
	if n.Name != "n" || n.NetType != "wire" || n.Type.Name != "reg" || len(n.Delay) != 1 || q.Name != "q" || q.Type.Name != "int" {
		t.Errorf("unexpected declarations: %+v %+v", n, q)
	}
}

func TestNetStrengthMissingExpression(t *testing.T) {
	mustReport(t,
		"module m; wire (strong0, strong1) logic #1 a = 1, b = ; endmodule",
		"module m; wire (strong0, strong1) logic #1 a = , b = 0; endmodule",
	)
}

// LRM A.2.2.2 requires a pair even when the net has an initializer.
func TestDriveStrengthLength(t *testing.T) {
	const (
		single = "expected 2 drive strengths, got 1"
		triple = "expected 2 drive strengths, got 3"
		pull   = "expected 1 or 2 pull strengths, got 3"
	)
	for _, tc := range []struct{ item, clause, want string }{
		{"wire (strong1) a;", "A.2.2.2", single},
		{"wire (strong1,weak0,pull1) b=1;", "A.2.2.2", triple},
		{"wire (highz0) logic n = 1;", "A.2.2.2", single},
		{"trireg (weak1) t;", "A.2.2.2", single},
		{"assign (strong1) y = a;", "A.2.2.2", single},
		{"assign (strong1,weak0,pull1) y = a;", "A.2.2.2", triple},
		{"and (strong1) (y,a,b);", "A.2.2.2", single},
		{"and (strong1,weak0,pull1) (y,a,b);", "A.2.2.2", triple},
		{"udp_t (strong1) u(y,a);", "A.2.2.2", single},
		{"udp_t (strong1,weak0,pull1) u(y,a);", "A.2.2.2", triple},
		{"pullup (strong1,weak0,pull1) (y);", "A.3.2", pull},
		{"pulldown (strong1,weak0,pull1) (y);", "A.3.2", pull},
	} {
		_, errs := parseSrc(t, "module m; "+tc.item+" endmodule")
		if len(errs) != 1 || errs[0].Clause != tc.clause || errs[0].Message != tc.want {
			t.Errorf("%s: want one %s error %q, got %+v", tc.item, tc.clause, tc.want, errs)
		}
	}
	mustAccept(t,
		"module m; trireg (small) a; trireg (medium) logic b; trireg (large) c; endmodule",
		"module m; pullup (strong1) (a); pulldown (weak0) (b); pullup (weak0,strong1) (c); endmodule",
		"module m; wire (highz0,strong1) a=1; assign (strong1,weak0) y=a; udp_t (strong1,weak0) u(y,a); endmodule",
	)
}
