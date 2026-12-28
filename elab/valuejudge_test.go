package elab

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// valueRules are pieces of code that are right for some values of N and wrong
// for others, with the clause of the rule and the rule itself, written here
// apart from what svparse does.
var valueRules = []struct {
	name, clause, code string
	legal              func(n int) bool
	moduleOnly         bool // no declaration of a class
}{
	{"count", "10.9", "int e[N]; initial e = '{1, 1, 1};", func(n int) bool { return n == 3 }, true},
	{"nonblocking", "10.9", "int e[N]; initial e <= '{1, 1, 1};", func(n int) bool { return n == 3 }, true},
	{"continuous", "10.9", "int e[N]; assign e = '{1, 1, 1};", func(n int) bool { return n == 3 }, true},
	{"initializer", "10.9", "int e[N] = '{1, 1, 1};", func(n int) bool { return n == 3 }, false},
	{"localparam", "10.9", "localparam int L = N + 1; int e[L] = '{1, 1, 1};", func(n int) bool { return n == 2 }, false},
	{"typedef", "10.9", "typedef int t[N]; t e = '{1, 1, 1};", func(n int) bool { return n == 3 }, false},
	{"vector", "10.9", "logic [N:1] e = '{1, 1, 1};", func(n int) bool { return n == 3 }, false},
	{"packed array", "10.9", "logic [N:1][7:0] e = '{1, 1, 1};", func(n int) bool { return n == 3 }, false},
	{"inner dimension", "10.9", "int e[2][N] = '{'{1, 1, 1}, '{default: 0}};", func(n int) bool { return n == 3 }, false},
	{"outer dimension", "10.9", "int e[N][2] = '{'{1, 1}, '{1, 1}, '{1, 1}};", func(n int) bool { return n == 3 }, false},
	{"replication", "10.9", "int e[3] = '{N{1}};", func(n int) bool { return n == 3 }, false},
	{"replications", "10.9", "int e[N] = '{3{1}};", func(n int) bool { return n == 3 }, false},
	{"member", "10.9", "struct {int a; int b[N];} e = '{0, '{1, 1, 1}};", func(n int) bool { return n == 3 }, false},
	{"named member", "10.9", "struct {int a; int b[N];} e = '{a: 0, b: '{1, 1, 1}};", func(n int) bool { return n == 3 }, false},
	{"index", "10.9.1", "int e[N] = '{2: 1, default: 0};", func(n int) bool { return n > 2 }, false},
	{"repeated index", "10.9.1", "int e[9] = '{N: 1, 3: 1, default: 0};", func(n int) bool { return n != 3 }, false},
	{"no value", "10.9", "int e[N] = '{0: 1};", func(n int) bool { return n == 1 }, false},
	{"default", "", "int e[N] = '{default: 0};", func(n int) bool { return true }, false},
	{"union", "7.3.1", "union packed {logic [N-1:0] a; logic [2:0] b;} e;", func(n int) bool { return n == 3 }, false},
	{"union typedef", "7.3.1", "typedef union packed {logic [2:0] b; logic [N-1:0] a;} t;", func(n int) bool { return n == 3 }, false},
	{"union member", "7.3.1", "struct packed {union packed {logic [N-1:0] a; logic [2:0] b;} u; logic c;} e;", func(n int) bool { return n == 3 }, false},
	{"soft union", "", "union soft packed {logic [N-1:0] a; logic [2:0] b;} e;", func(n int) bool { return true }, false},
	{"tagged union", "", "union tagged packed {logic [N-1:0] a; logic [2:0] b;} e;", func(n int) bool { return true }, false},
	{"concatenation", "10.10", "int e[N]; initial e = {1, 1, 1};", func(n int) bool { return n == 3 }, true},
	{"stream", "11.4.14", "logic [N:0] e; logic [2:0] a; initial e = {>>{a}};", func(n int) bool { return n >= 2 }, true},
	{"unpack", "11.4.14.3", "logic [N-1:0] e; logic [2:0] a; initial {>>{e}} = a;", func(n int) bool { return n <= 3 }, true},
	{"unpack from", "11.4.14.3", "logic [2:0] e; logic [N-1:0] a; initial {<<{e}} = a;", func(n int) bool { return n >= 3 }, true},
	{"nonblocking unpack", "11.4.14.3", "logic [2:0] e; logic [N-1:0] a; initial {<<{e}} <= a;", func(n int) bool { return n >= 3 }, true},
	{"continuous unpack", "11.4.14.3", "logic [2:0] e; logic [N-1:0] a; assign {>>{e}} = a;", func(n int) bool { return n >= 3 }, true},
	{"continuous stream", "11.4.14", "logic [2:0] e; logic [N-1:0] a; assign e = {>>{a}};", func(n int) bool { return n <= 3 }, true},
	{"stream of an array", "11.4.14", "int e[2]; byte a[N]; initial e = {>>{a, a, a}};", func(n int) bool { return n <= 2 }, true},
	{"member default", "10.9", "struct {int a[N] = '{1, 1, 1};} e;", func(n int) bool { return n == 3 }, false},
	{"array size in a function", "7.4.2", "function automatic void f(); int a[N-2]; endfunction", func(n int) bool { return n > 2 }, true},
	{"formal size", "7.4.2", "function automatic void f(int a[N-2]); endfunction", func(n int) bool { return n > 2 }, true},
	{"always range", "16.12.11", "logic c, a; assert property (@(posedge c) always [2:N] a);", func(n int) bool { return n >= 2 }, true},
	{"strong always range", "16.12.11", "logic c, a; assert property (@(posedge c) s_always [2:N] a);", func(n int) bool { return n >= 2 }, true},
	{"slice", "11.4.14.2", "int e, a; initial e = {<<(N-2){a}};", func(n int) bool { return n > 2 }, true},
	{"alias", "10.11", "wire [2:0] a; wire [N-1:0] b; alias a = b;", func(n int) bool { return n == 3 }, true},
	{"gates", "28.3.6", "wire [2:0] o; wire i; and g [N-1:0] (o, i, i);", func(n int) bool { return n == 3 }, true},
	{"array size", "7.4.2", "int e[N-2];", func(n int) bool { return n > 2 }, false},
	{"array size of a typedef", "7.4.2", "typedef int t[N-2]; t e;", func(n int) bool { return n > 2 }, false},
	{"array size of a typedef in a function", "7.4.2", "function automatic void f(); typedef int t[N-2]; t e; endfunction", func(n int) bool { return n > 2 }, true},
	{"array size of a localparam", "7.4.2", "localparam int L = N - 2; int e[L];", func(n int) bool { return n > 2 }, false},
	{"delay", "16.7", "logic c, a; assert property (@(posedge c) a ##[2:N] a);", func(n int) bool { return n >= 2 }, true},
	{"past", "16.9.3", "logic c, a; assert property (@(posedge c) a |-> $past(a, N - 1));", func(n int) bool { return n >= 2 }, true},
	{"repetition", "16.9.2", "logic c, a; assert property (@(posedge c) a [*2:N] ##1 a);", func(n int) bool { return n >= 2 }, true},
	{"ref argument", "13.5.2", "function automatic void f(ref logic [N-1:0] x); endfunction logic [2:0] v; initial f(v);", func(n int) bool { return n == 3 }, true},
	{"ref actual", "13.5.2", "function automatic void f(ref logic [2:0] x); endfunction logic [N-1:0] v; initial f(v);", func(n int) bool { return n == 3 }, true},
}

// valuePlaces are the ways for a piece of code to be given a value of N other
// than the declared one, D. inst is the value it is judged with.
var valuePlaces = []struct {
	name, src string
	class     bool
	silent    bool // the code is in a block that no instance has
}{
	{"out-of-block method", "class s #(int N = D); extern function automatic void z(); endclass function automatic void s::z(); BODY endfunction module m; s #(I) h; endmodule", true, false},
	{"out-of-block task in a package", "package p; class s #(int N = D); extern task automatic z(); endclass task automatic s::z(); BODY endtask endpackage module m; p::s #(I) h; endmodule", true, false},
	{"out-of-block method in a module", "module s #(int N = D); class c; extern function automatic void z(); endclass function automatic void c::z(); BODY endfunction c h; endmodule module m; s #(I) u(); endmodule", true, false},
	{"parameter", "module s #(int N = D); CODE endmodule module m; s #(I) u(); endmodule", false, false},
	{"defparam", "module s #(int N = D); CODE endmodule module m; s u(); defparam u.N = I; endmodule", false, false},
	{"instance array", "module s #(int N = D); CODE endmodule module m; s #(I) u[2](); endmodule", false, false},
	{"two instances", "module s #(int N = D); CODE endmodule module m; s #(I) u(); s #(I) v(); endmodule", false, false},
	{"interface", "interface s #(int N = D); CODE endinterface module m; s #(I) u(); endmodule", false, false},
	{"selected block", "module s #(int N = D); if (N == I) begin : g CODE end endmodule module m; s #(I) u(); endmodule", false, false},
	{"other block", "module s #(int N = D); if (N != I) begin : g CODE end endmodule module m; s #(I) u(); endmodule", false, true},
	{"loop block", "module s #(int K = D); for (genvar N = K; N < K + 1; N++) begin : g CODE end endmodule module m; s #(I) u(); endmodule", false, false},
	{"nested module", "module o #(int N = D); module s; CODE endmodule s u(); endmodule module m; o #(I) u(); endmodule", false, false},
	{"nested parameter", "module m; module s #(int N = D); CODE endmodule s #(I) u(); endmodule", false, false},
	{"class", "class s #(int N = D); CODE endclass module m; s #(I) h; endmodule", true, false},
	{"class in a module", "module s #(int N = D); class c; CODE endclass c h; endmodule module m; s #(I) u(); endmodule", true, false},
	{"type parameter", "module s #(type T = logic [D-1:0]); localparam int N = $bits(T); CODE endmodule module m; s #(logic [I-1:0]) u(); endmodule", false, false},
	{"package class", "package p; class c #(int V = D); localparam int W = V; endclass endpackage module s #(int K = D); localparam int N = p::c#(K)::W; CODE endmodule module m; s #(I) u(); endmodule", false, false},
}

// methodless matches the items of valueRules that only a module can hold.
var methodless = regexp.MustCompile(`\b(assign|alias|wire|assert|function)\b`)

func judged(t *testing.T, src string, statically bool) []diag.Diagnostic {
	t.Helper()
	return judgedFrom(t, src, "m", statically)
}

// judgedFrom is judged with another top-level module than m.
func judgedFrom(t *testing.T, src, top string, statically bool) []diag.Diagnostic {
	t.Helper()
	comp := compile(t, map[string]string{"t.sv": src})
	var set diag.Set
	set.AddAll(comp.Model().CheckStatements())
	set.AddAll(comp.Model().CheckNames())
	if !statically {
		_, ds := Elaborate(t.Context(), comp, Options{Tops: []string{top}, CheckAssignments: true})
		set.AddAll(ds)
	}
	return set.Sorted()
}

// A size or value that a parameter decides is judged with what each instance
// or specialization has, whatever the default is (LRM 23.10), and nowhere else.
func TestValuesJudgedPerInstance(t *testing.T) {
	cases := 0
	for _, p := range valuePlaces {
		for _, r := range valueRules {
			code, method := r.code, strings.Contains(p.src, "BODY")
			if method {
				// What a method can hold, with its statements bare.
				if code = strings.ReplaceAll(code, "initial ", ""); strings.Contains(code, "<=") || methodless.MatchString(code) {
					continue
				}
			} else if p.class && r.moduleOnly {
				continue
			}
			for declared := 1; declared <= 4; declared++ {
				for given := 1; given <= 4; given++ {
					src := strings.NewReplacer("CODE", code, "BODY", code, "I)", fmt.Sprint(given, ")"), "= I;", fmt.Sprint("= ", given, ";"), "[I-", fmt.Sprint("[", given, "-"),
						"= D", fmt.Sprint("= ", declared), "[D-", fmt.Sprint("[", declared, "-")).Replace(p.src)
					want := 0
					if !p.silent && !r.legal(given) {
						want = 1
					}
					cases++
					ds := judged(t, src, false)
					if len(ds) != want || want == 1 && ds[0].Clause != r.clause {
						t.Errorf("%s, %s, %d given %d: want %d of LRM %s, got %v\n%s", r.name, p.name, declared, given, want, r.clause, ds, src)
					}
					if ds := judged(t, src, true); len(ds) != 0 {
						t.Errorf("%s, %s, %d given %d: said without the instance: %v\n%s", r.name, p.name, declared, given, ds, src)
					}
				}
			}
		}
	}
	if cases < 5000 {
		t.Errorf("only %d cases", cases)
	}
}

// What rests on no parameter is judged where it is written, once, instantiated
// or not (LRM 23.10).
func TestFixedValuesJudgedWhereWritten(t *testing.T) {
	for _, r := range valueRules {
		for n := 1; n <= 4; n++ {
			for _, src := range []string{
				"module s; localparam int N = %d; CODE endmodule module m; endmodule",
				"module s #(int P = 1); localparam int N = %d; CODE endmodule module m; s #(2) u(); s #(3) v(); endmodule",
				"package p; localparam int N = %d; endpackage module s #(int P = 1); import p::*; CODE endmodule module m; s #(2) u(); endmodule",
			} {
				src = strings.Replace(fmt.Sprintf(src, n), "CODE", r.code, 1)
				want := 0
				if !r.legal(n) {
					want = 1
				}
				for _, statically := range []bool{true, false} {
					if r.clause == "13.5.2" && (statically || !strings.Contains(src, "s #(2) u()")) {
						continue // calls are judged in instances alone
					}
					if ds := judged(t, src, statically); len(ds) != want || want == 1 && ds[0].Clause != r.clause {
						t.Errorf("%s of %d, statically %v: want %d of LRM %s, got %v\n%s", r.name, n, statically, want, r.clause, ds, src)
					}
				}
			}
		}
	}
}
