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
// declared below it in a scope the call is written in: the value is not yet
// declared there (LRM 6.5), so the call reaches the task or function an
// enclosing scope or the compilation unit has (LRM 23.8.1), and its arguments
// are checked against it.
func TestCallOfAValueDeclaredBelow(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"$unit function", "function int f(int a); return a; endfunction module m; int x; initial x = f(1, 2); int f; assign f = x; endmodule"},
		{"enclosing module", "module m; function int f(int a); return a; endfunction int x; if (1) begin : g initial x = f(1, 2); int f; assign f = x; end endmodule"},
		{"$unit import", "package p; function int f(int a); return a; endfunction endpackage import p::*; module m; int x; initial x = f(1, 2); int f; assign f = x; endmodule"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls, counts := notCallableErrors(t, tc.src)
			if len(calls) != 0 || len(counts) != 1 {
				t.Errorf("got %q and %q, want only the argument count", calls, counts)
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
	} {
		t.Run(src, func(t *testing.T) {
			if calls, _ := notCallableErrors(t, src); len(calls) != 0 {
				t.Errorf("unexpected: %q", calls)
			}
		})
	}
}

// TestCalleeInAPackageAboveAValue: the name check finds a callee as the binder
// does, so a call in a package above a package variable of the same name
// reaches the compilation unit's function, which a package shall not refer
// to (LRM 26.2); with no such function the call is of the variable (LRM 13.5).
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
		{"value below", unit + "package p; function int g(); return f(1); endfunction int f; endpackage", "26.2"},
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
