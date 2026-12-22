package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// notCallableErrors is what CheckNames reports for src under LRM 13.5 as a
// call of something that is not a task or function, and its argument-count
// errors.
func notCallableErrors(t *testing.T, src string) (calls, counts []string) {
	t.Helper()
	for _, d := range checkNames(t, src) {
		switch {
		case d.Code == diag.CodeInvalidExpression && d.Clause == "13.5":
			calls = append(calls, d.Message)
		case d.Code == diag.CodeArgumentCount:
			counts = append(counts, d.Message)
		}
	}
	return calls, counts
}

// TestCallOfAValue covers LRM 13.5 (Syntax 13-3): only a task or function is
// called, and each value named a callee is reported.
func TestCallOfAValue(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"variable", "module m; int v; initial v(1); endmodule", `"v"`},
		{"operand", "module m; int v, x; initial x = v(1) + 1; endmodule", `"v"`},
		{"net", "module m; wire w; initial w(1); endmodule", `"w"`},
		{"parameter", "module m; parameter P = 1; int x; initial x = P(1); endmodule", `"P"`},
		{"downward", "module o; int v; endmodule module m; o u(); initial u.v(1); endmodule", `"u.v"`},
		{"package", "package p; int v; endpackage module m; initial p::v(1); endmodule", `"p::v"`},
		{"class property", "class C; int v; endclass module m; C h = new; initial h.v(1); endmodule", `"h.v"`},
		{"struct member", "module m; struct { int a; } s; initial s.a(1); endmodule", `"s.a"`},
		{"value declared below with nothing outward", "module m; int x; initial x = f(1); int f; endmodule", `"f"`},
		{"declared below, an import in the same scope", "package p; function int f(int a); return a; endfunction endpackage module m; import p::*; int x; initial x = f(1); int f; endmodule", `"f"`},
		// A local variable formal argument and a local variable of a
		// sequence are values (LRM 16.8.2, 16.10).
		{"local formal", "module m; logic clk; int v; sequence s(local input int a); (1, a = v) ##1 a(1); endsequence assert property (@(posedge clk) s(v)); endmodule", `"a"`},
		{"local formal inherited", "module m; logic clk; int v; sequence s(local input int a, b); (1, b = v) ##1 b(1); endsequence assert property (@(posedge clk) s(v, v)); endmodule", `"b"`},
		{"local formal in an assertion variable's assignment", "module m; logic clk, a; sequence s(local input int p); int z = p(1); (a, z = 1) ##1 z == 1; endsequence assert property (@(posedge clk) s(1)); endmodule", `"p"`},
		{"earlier local in a later assignment", "module m; logic clk, a; sequence s; int y = 1, z = y(1); (a, z = 1) ##1 z == 1; endsequence assert property (@(posedge clk) s); endmodule", `"y"`},
		{"property local in an assignment", "module m; logic clk, a; property q; int y = 1; int z = y(1); (a, z = 1) |-> z == 1; endproperty assert property (@(posedge clk) q); endmodule", `"y"`},
		{"package sequence", "package pk; sequence s(local input int p); int z = p(1); (1, z = 1) ##1 z == 1; endsequence endpackage", `"p"`},
		{"interface property", "interface i; logic a; property q(local input int p); int z = p(2); (a, z = 1) |-> z == 1; endproperty endinterface", `"p"`},
		// The names of std::randomize's constraints, and those not listed in
		// "with (a)", are of the scope of the call (LRM 18.12, 18.7).
		{"std::randomize constraint", "module m; int f, x; initial void'(std::randomize(x) with { x < f(1); }); endmodule", `"f"`},
		{"restricted constraint", "class C; rand int x; function int f(int a); return a; endfunction endclass module m; int f; C h = new; initial void'(h.randomize() with (x) { x < f(1); }); endmodule", `"f"`},
		{"earlier local in a property's later declaration", "module m; logic clk, a; function int w(int x); return x; endfunction property q; int w = 3; int z = w(1); (a, z = w) |-> z == 1; endproperty assert property (@(posedge clk) q); endmodule", `"w"`},
		{"local called in the body", "module m; logic clk, a; function int w(int x); return x; endfunction sequence s; int w = 2; (a, w = 1) ##1 w(1) == 1; endsequence assert property (@(posedge clk) s); endmodule", `"w"`},
		{"inherited local formal of a property", "module m; logic clk, a; property q(local input int b, c); (a, b = 1) |-> c(1) == 1; endproperty assert property (@(posedge clk) q(1, 2)); endmodule", `"c"`},
		{"sequence local variable", "module m; logic clk, a; sequence s; int x; (1, x = a) ##1 x(1); endsequence assert property (@(posedge clk) s); endmodule", `"x"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls, _ := notCallableErrors(t, tc.src)
			if len(calls) != 1 || !strings.Contains(calls[0], tc.want) {
				t.Errorf("got %q, want one error naming %s", calls, tc.want)
			}
		})
	}
}

// TestCallOfAValueDeclaredBelow covers a call above a value of the same name
// declared below it in a scope the call is written in: for a call, all the
// identifiers to the end of the scope are searched, and a match binds it (LRM
// 26.3), so the call is of the value (LRM 13.5), whatever an outer scope or
// the compilation unit declares, and its arguments are not checked against a
// function.
func TestCallOfAValueDeclaredBelow(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"$unit function", "function int f(int a); return a; endfunction module m; int x; initial x = f(1, 2); int f; assign f = x; endmodule"},
		{"enclosing module", "module m; function int f(int a); return a; endfunction int x; if (1) begin : g initial x = f(1, 2); int f; assign f = x; end endmodule"},
		{"$unit import", "package p; function int f(int a); return a; endfunction endpackage import p::*; module m; int x; initial x = f(1, 2); int f; assign f = x; endmodule"},
		{"class property", "function int f(int a); return a; endfunction class C; function int m(); return f(1, 2); endfunction int f; endclass"},
		{"method variable", "function int f(int a); return a; endfunction class C; function int m(); int y = f(1, 2); int f; return y; endfunction endclass"},
		{"inherited property", "function int f(int a); return a; endfunction class B; int f; endclass class D extends B; function int m(); return f(1, 2); endfunction endclass"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls, counts := notCallableErrors(t, tc.src)
			if len(calls) != 1 || len(counts) != 0 {
				t.Errorf("got %q and %q, want only the call of a value", calls, counts)
			}
		})
	}
}

// TestCallsOfTasksAndFunctions covers what may be called (LRM 13.5), and a
// formal argument of a sequence that is not a local variable, whose actual is
// substituted for it (LRM 16.8).
func TestCallsOfTasksAndFunctions(t *testing.T) {
	for _, src := range []string{
		"module m; function automatic int f(int n); return n <= 1 ? 1 : n * f(n - 1); endfunction int x; initial x = f(3); endmodule",
		"module m; task t(int a); endtask initial t(1); endmodule",
		"class C; int v; function int g(int a); return a; endfunction function int h(); return this.g(1) + g(2); endfunction endclass module m; C c = new; int x; initial x = c.g(1); endmodule",
		"module m; int q[$]; string s; int x; initial x = q.size() + s.len(); endmodule",
		"module m; let l(a) = a + 1; int x; initial x = l(1); endmodule",
		"module m; logic clk, a; int y; sequence s1(x); x; endsequence sequence s2(sequence y); y(a); endsequence assert property (@(posedge clk) s2(s1(a))); endmodule",
		"module m; function int f(int a); return a; endfunction int x; initial x = f(1); int g; endmodule",
		// A task or function declared below the call still binds it (LRM 26.3).
		"module m; int x; initial x = f(1); function int f(int a); return a; endfunction endmodule",
		"class C; function int m(); return g(1); endfunction function int g(int a); return a; endfunction endclass",
		// In an unrestricted inline constraint block a name begins in the
		// object's class (LRM 18.7), which is not followed yet: a value of
		// the scope of the call is not taken for the callee (see
		// ObjectInlineConstraints).
		"class D; function int v(int a); return a; endfunction endclass class C; rand int x; D o = new; function int f(int a); return a; endfunction endclass module leaf; int v; endmodule module m; leaf o(); int f; C h = new; initial begin void'(h.randomize() with { x < o.v(1); }); void'(h.randomize() with { x < f(1); }); end endmodule",
		"class C; rand int x; function int f(int a); return a; endfunction function int t(); int f; return this.randomize() with { x < f(1); }; endfunction function int u(); int f; return randomize() with { x < f(2); }; endfunction endclass",
		// A local variable's declaration assignment sees only the locals
		// declared before it (LRM 16.10); a later one does not hide the
		// module's function (LRM 16.8.2).
		"module m; logic clk, a; function int w(int x); return x; endfunction sequence s1; int z = w(1), w = 2; (a, z = w) ##1 z == 1; endsequence property p2; int z = w(1); int w = 3; (a, z = w) |-> z == 1; endproperty assert property (@(posedge clk) s1); assert property (@(posedge clk) p2); endmodule",
		// An inner block's variable is not visible to the call.
		"function int f(int a); return a; endfunction module m; int y; initial begin y = f(1); begin int f; f = y; end end endmodule",
	} {
		t.Run(src, func(t *testing.T) {
			if calls, _ := notCallableErrors(t, src); len(calls) != 0 {
				t.Errorf("unexpected: %q", calls)
			}
		})
	}
}

// TestCalleeInAPackageAboveAValue: a call in a package is bound to the
// package's own variable of that name, declared below it (LRM 26.3), so it is
// a call of a value (LRM 13.5) and refers to nothing of the compilation unit;
// with no such variable the unit's function is reached, which a package shall
// not refer to (LRM 26.2).
func TestCalleeInAPackageAboveAValue(t *testing.T) {
	clauses := func(src string) []string {
		var out []string
		for _, d := range checkNames(t, src) {
			out = append(out, d.Clause)
		}
		return out
	}
	unit := "function int f(int a); return a; endfunction "
	for _, tc := range []struct{ name, src, want string }{
		{"value below", unit + "package p; function int g(); return f(1); endfunction int f; endpackage", "13.5"},
		{"no value", unit + "package p; function int g(); return f(1); endfunction endpackage", "26.2"},
		{"no unit function", "package p; function int g(); return f(1); endfunction int f; endpackage", "13.5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := clauses(tc.src); len(got) != 1 || got[0] != tc.want {
				t.Errorf("got clauses %q, want one %s", got, tc.want)
			}
		})
	}
}
