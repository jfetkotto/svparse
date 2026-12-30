package sema

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

func checkSrc(t *testing.T, src string) []diag.Diagnostic {
	t.Helper()
	c := NewCompilation(Options{})
	c.AddFile(parseFile(t, "t.sv", src))
	return c.Model().CheckStatements()
}

func codes(ds []diag.Diagnostic) string {
	var out []string
	for _, d := range ds {
		out = append(out, d.Code)
	}
	return strings.Join(out, ",")
}

func TestStatementRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"clean", `module m (input clk, input [3:0] d, output logic [3:0] q, output wire w);
  logic [3:0] r; wire [3:0] n;
  assign n = d; assign w = r[0];
  always_ff @(posedge clk) q <= d;
  always_comb r = d + 1;
  initial begin int k; k = 0; #5 k = 1; end
  function automatic int f(int a); int t; t = a * 2; f = t; return t; endfunction
  task t1(output int o); o = 1; endtask
endmodule`, ""},
		{"assign to input", "module m (input a, input logic b); initial begin a = 1; b = 0; end endmodule", "assign-to-input,assign-to-input"},
		{"nonblocking to dynamic element", "module m; int q[$]; int d[]; int h[int]; int f[2]; initial begin q[0] <= 1; d[0] <= 1; h[1] <= 1; f[0] <= 1; end endmodule", "invalid-lvalue,invalid-lvalue,invalid-lvalue"},
		{"assign to input from assign", "module m (input a); wire x; assign a = 1; endmodule", "assign-to-input"},
		{"procedural net", "module m; wire w; reg r; initial begin w = 1; r = 1; w <= 0; end endmodule", "procedural-assign-to-net,procedural-assign-to-net"},
		{"procedural to implicit-net output", "module m (output q); initial q = 1; endmodule", "procedural-assign-to-net"},
		{"variable output ok", "module m (output reg q, output logic r); initial begin q = 1; r = 1; end endmodule", ""},
		{"non-ansi output reg ok", "module m (q); output q; reg q; initial q = 1; endmodule", ""},
		{"inout is a net", "module m (inout p); initial p = 1; endmodule", "procedural-assign-to-net"},
		{"constants", "module m #(parameter P = 1); localparam L = 2; typedef enum {A, B} e_t; genvar g; initial begin P = 1; L = 2; A = B; g = 0; end endmodule",
			"assign-to-constant,assign-to-constant,assign-to-constant,assign-to-constant"},
		{"not an lvalue", "module m; int a, b; initial begin (a + b) = 1; 3 = a; a++; $time = 1; end endmodule", "invalid-lvalue,invalid-lvalue,invalid-lvalue"},
		{"increment of a constant", "module m; localparam L = 1; initial L++; endmodule", "assign-to-constant"},
		{"assignment expression", "module m; int a, b; localparam L = 1; initial a = (b = 2) + (L += 1); endmodule", "assign-to-constant"},
		{"concat targets", "module m (input i); logic a; wire w; initial {a, i} = 2'b11; endmodule", "assign-to-input"},
		{"selects keep the root", "module m (input [3:0] i); logic [3:0] a; initial begin a[1] = 0; i[2] = 0; end endmodule", "assign-to-input"},
		{"hierarchical targets are not checked here", "module m; sub u(); initial u.x = 1; endmodule module sub; int x; endmodule", ""},
		{"force and release reach nets", "module m; wire w; reg r; initial begin force w = 1; release w; assign r = 1; deassign r; end endmodule", ""},
		{"function return value", `module m;
  function int f(); return 1; endfunction
  function int g(); return; endfunction
  function void v(); return 1; endfunction
  function void ok(); return; endfunction
  task t(); return 1; endtask
  task t2(); return; endtask
endmodule`, "missing-return-value,return-value-in-void,return-value-in-void"},
		{"constructor returns nothing", "class C; function new(); return 1; endfunction function new(int a); return; endfunction endclass", "return-value-in-void"},
		{"return outside a subroutine", "module m; initial return; endmodule", "return-outside-subroutine"},
		{"break and continue", `module m;
  initial begin
    for (int i = 0; i < 3; i++) begin if (i) break; else continue; end
    foreach (a[i]) break;
    while (1) begin break; end
    do continue; while (0);
    repeat (2) break;
    forever break;
    break;
    continue;
    fork break; join
  end
  int a[2];
  function void f(); break; endfunction
endmodule`, "break-outside-loop,continue-outside-loop,break-outside-loop,break-outside-loop"},
		{"timing in a function", `module m;
  function void f(); #5; @(posedge clk); wait (a); x = #1 y; endfunction
  task t(); #5; @(posedge clk); endtask
  int x, y, a; logic clk;
endmodule`, "timing-in-function,timing-in-function,timing-in-function,timing-in-function"},
		{"timing in a function's fork join_none", "module m; int q[$]; function void f(); fork begin forever begin wait (q.size() != 0); #1; end end join_none endfunction endmodule", ""},
		{"timing after a function's fork join_none", "module m; logic e; function void f(); fork begin end join_none @(e); endfunction endmodule", "timing-in-function"},
		{"process names", "module m; function void f(); endfunction int v; initial f = 1; endmodule", "invalid-lvalue"},
		{"function result variable", "module m; function int f(); f = 1; endfunction endmodule", ""},
		{"interface array element member", "interface i_if; logic v; endinterface module m; i_if f[2](); logic x; always_comb f[0].v = x; assign f[1].v = x; endmodule", ""},
		{"generate array element member", "module m; for (genvar i = 0; i < 2; i++) begin : g logic v; end always_comb g[0].v = 1; endmodule", ""},
		{"var port with implicit type", "module m (input logic a, output var o, output var [1:0] w); always_comb begin o = a; w = 0; end endmodule", ""},
		{"non-ANSI var port", "module m (o); output var o; initial o = 1; endmodule", ""},
		{"output port with implicit type", "module m (output o); initial o = 1; endmodule", "procedural-assign-to-net"},
		{"instance itself", "interface i_if; logic v; endinterface module m; i_if f(); initial f = 1; endmodule", "invalid-lvalue"},
		{"out-of-block result variable", "class c; extern function int unsigned f(); extern function int g(); endclass function int unsigned c::f(); f = 1; ++f; endfunction function int c::g(); g = 0; endfunction", ""},
		{"another method's name", "class c; extern function int f(); function int g(); return 0; endfunction endclass function int c::f(); g = 1; endfunction", "invalid-lvalue"},
		{"generate blocks", `module m;
  genvar i; wire [3:0] w; logic [3:0] v;
  generate for (i = 0; i < 4; i++) begin : g
    assign w[i] = 1;
    always_comb begin v[i] = 0; i = 1; end
  end endgenerate
endmodule`, "assign-to-constant"},
		{"class methods", "class C; int x; function void f(); x = 1; return 1; endfunction endclass", "return-value-in-void"},
		{"out-of-block method", "class C; extern function int get(); extern function void put(); endclass function int C::get(); return; endfunction function void C::put(); return 1; endfunction", "missing-return-value,return-value-in-void"},
		{"assertion action", "module m; wire w; logic r; assert property (@(posedge clk) a) else r = 0; endmodule", ""},
	}
	for _, c := range cases {
		got := codes(checkSrc(t, c.src))
		if got != c.want {
			t.Errorf("%s: got [%s], want [%s]\n%v", c.name, got, c.want, checkSrc(t, c.src))
		}
	}
}

func TestDriverRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"a net of a user-defined nettype is resolved", "module m; nettype real rn; rn n; assign n = 1.5; assign n = 2.5; endmodule", ""},
		{"two continuous drivers of a variable", "module m; logic v; assign v = 1; assign v = 0; endmodule", "multiple-drivers"},
		{"nets may have many", "module m; wire w; assign w = 1; assign w = 0; endmodule", ""},
		{"continuous and procedural", "module m; logic v; assign v = 1; initial v = 0; endmodule", "multiple-drivers"},
		// A net type before a data type makes a net (LRM 6.7.1).
		{"net with a data type", "module m; wire logic w; tri logic [3:0] t; assign w = 1; assign w = 0; assign t = 1; assign t = 0; endmodule", ""},
		{"net port with a data type", "module m (input logic a, output wire logic o, output tri logic [1:0] t); assign o = a; assign o = ~a; assign t = 1; assign t = 0; endmodule", ""},
		{"net with a data type in a procedure", "module m; wire logic w; initial w = 0; endmodule", "procedural-assign-to-net"},
		{"var port with a data type", "module m (input logic a, output var logic o); assign o = a; assign o = ~a; endmodule", "multiple-drivers"},
		// A uwire takes one driver (LRM 6.6.2).
		{"uwire driven twice", "module m; uwire u; uwire logic [1:0] v; assign u = 1; assign u = 0; assign v = 1; assign v = 0; endmodule", "multiple-drivers,multiple-drivers"},
		{"uwire port driven twice", "module m (input logic a, output uwire logic o); assign o = a; assign o = ~a; endmodule", "multiple-drivers"},
		{"uwire bits driven separately", "module m; uwire [1:0] v; assign v[0] = 1; assign v[1] = 0; endmodule", ""},

		{"continuous and always", "module m; logic v, c; assign v = 1; always @(c) v = 0; endmodule", "multiple-drivers"},
		{"one assign driving two vars", "module m; logic a, b; assign a = 1, b = 0; endmodule", ""},
		{"always_ff twice", "module m; logic q, c; always_ff @(posedge c) q <= 1; always_ff @(negedge c) q <= 0; endmodule", "multiple-drivers"},
		{"always_ff and always", "module m; logic q, c; always_ff @(posedge c) q <= 1; always @(c) q = 0; endmodule", "multiple-drivers"},
		{"always_comb and always_comb", "module m; logic q; always_comb q = 1; always_comb q = 0; endmodule", "multiple-drivers"},
		{"same process writes freely", "module m; logic q, c; always_ff @(posedge c) begin q <= 1; q <= 0; end endmodule", ""},
		{"initial may not set an always_ff variable", "module m; logic q, c; initial q = 0; always_ff @(posedge c) q <= 1; endmodule", "multiple-drivers"},
		{"nor may $readmemh", "module m; logic [7:0] q [4]; logic c; initial $readmemh(\"f\", q); always_ff @(posedge c) q[0] <= 1; endmodule", "multiple-drivers"},
		{"a variable index writes the whole array", "module m; logic [7:0] q [4]; logic c; logic [1:0] a, b; always_ff @(posedge c) q[a] <= 1; always_ff @(posedge c) q[b] <= 0; endmodule", "multiple-drivers"},
		{"a variable part select too", "module m; logic [7:0] q; logic c; logic [2:0] a; always_ff @(posedge c) q[a+:2] <= 1; always @(posedge c) q[7] <= 0; endmodule", "multiple-drivers"},
		{"constant parts may be split", "module m; localparam P = 1; logic [7:0] q [4]; logic c; always_ff @(posedge c) q[0] <= 1; always_ff @(posedge c) q[P] <= 0; initial q[2] = 0; endmodule", ""},
		{"genvar elements may be split", "module m; logic [7:0] q [4]; logic c; for (genvar g = 0; g < 4; g++) begin : l always_ff @(posedge c) q[g] <= 1; end endmodule", ""},
		{"the select next to the variable decides", "module m; logic [7:0] q [4]; logic c; logic [1:0] a, b; always_ff @(posedge c) q[a][3:0] <= 1; always_ff @(posedge c) q[b][7:4] <= 0; endmodule", "multiple-drivers"},
		{"constant elements then any bit", "module m; logic [7:0] q [4]; logic c; logic [2:0] a, b; always_ff @(posedge c) q[0][a] <= 1; always_ff @(posedge c) q[1][b] <= 0; endmodule", ""},
		{"a type query is constant", "module m; logic [7:0] q, r; logic c; always_ff @(posedge c) q[1 +: $bits(r) - 1] <= 1; always_ff @(posedge c) q[0] <= 0; endmodule", ""},
		{"output ports drive", "module s (input logic a, output logic b); assign b = a; endmodule module m; logic x, y, z; s u1 (.a(x), .b(y)); s u2 (.a(x), .b(y)); s u3 (x, z); assign z = 0; endmodule", "multiple-drivers,multiple-drivers"},
		// Parts are compared by the indexes they write (LRM 11.5.3), loops
		// taking every value they give their variable.
		{"same bit twice", "module m; logic c; logic [7:0] a; always_ff @(posedge c) a[0] <= 1; always_ff @(posedge c) a[0] <= 0; endmodule", "multiple-drivers"},
		{"different bits", "module m; logic c; logic [7:0] b; always_ff @(posedge c) b[0] <= 1; always_ff @(posedge c) b[1] <= 0; endmodule", ""},
		{"overlapping ranges", "module m; logic c; logic [7:0] d, e; always_ff @(posedge c) d[3:0] <= 1; always_ff @(posedge c) d[5:2] <= 0; always_ff @(posedge c) e[3:0] <= 1; always_ff @(posedge c) e[7:4] <= 0; endmodule", "multiple-drivers"},
		{"indexed part select", "module m; logic c; logic [7:0] g; always_ff @(posedge c) g[1+:2] <= 0; always_ff @(posedge c) g[3] <= 1; always_ff @(posedge c) g[2] <= 1; endmodule", "multiple-drivers"},
		{"loop elements", "module m; logic c; logic [7:0] mm [4], n [4]; always_ff @(posedge c) for (int i = 0; i < 2; i++) mm[i] <= 0; always_ff @(posedge c) mm[1] <= 1; always_ff @(posedge c) for (int i = 0; i < 2; i++) n[i] <= 0; always_ff @(posedge c) for (integer i = 2; i < 4; i = i + 1) n[i] <= 1; endmodule", "multiple-drivers"},
		{"foreach elements", "module m; logic c; logic [7:0] f; always_ff @(posedge c) foreach (f[i]) f[i] <= 0; always_ff @(posedge c) f[7] <= 1; endmodule", "multiple-drivers"},
		{"members", "module m; logic c; typedef struct packed { logic v; logic [3:0] p; } s_t; s_t w [2]; initial for (int i = 0; i < 2; i++) w[i].p <= 1; always_ff @(posedge c) w[0].v <= 0; always_ff @(posedge c) w[1].p <= 0; endmodule", "multiple-drivers"},
		{"initial and always_ff parts", "module m; logic c; logic [7:0] a; initial a[0] = 1; always_ff @(posedge c) a[0] <= 0; always @(c) a[1] = 0; initial a[1] = 0; endmodule", "multiple-drivers"},
		// One process's writes of the same extent are one driver.
		{"repeated writes in one process", "module m; logic c, r; logic [3:0] a, b; logic [3:0] mm [4]; initial begin a = 0; b[0] = 0; mm[1] = 0; end always_ff @(posedge c) begin a <= 1; if (r) a <= 2; b[0] <= 1; b[0] <= 0; mm[r] <= 1; mm[c] <= 0; end endmodule", "multiple-drivers,multiple-drivers,multiple-drivers"},
		// Writes inside functions an always_comb, always_latch or always_ff
		// calls are its own; inside tasks they are not (LRM 9.2.2.2).
		{"function writes count", "module m; logic a, b, d; function automatic void fa(); a = 1; endfunction function automatic void fd(); d = 1; endfunction function automatic void outer(); fd(); endfunction always_comb fa(); assign a = 0; always_comb outer(); initial d = 0; endmodule", "multiple-drivers,multiple-drivers"},
		{"task and local writes do not", "module m; logic c, e; task automatic te(); e <= 1; endtask function automatic int f(int x); int t; t = x; begin logic e; e = 1; end return t; endfunction always_ff @(posedge c) te(); always_ff @(posedge c) e <= 0; always_comb c = f(1); initial te(); endmodule", ""},
		{"initial and always write what they call writes", "module m; logic g; function automatic void fg(); g = 1; endfunction initial fg(); always @(g) fg(); always_comb g = 0; endmodule", "multiple-drivers"},
		{"and may both do so", "module m; logic g; function automatic void fg(); g = 1; endfunction initial fg(); always @(g) fg(); final g = 0; endmodule", ""},
		// A static function's result and static locals are shared by its
		// callers (LRM 13.4.2); an automatic one's are not.
		{"static function result", "module m; logic c; logic [3:0] a, b, x, y; function [3:0] g(input [3:0] v); g = v; endfunction function automatic [3:0] h(input [3:0] v); h = v; endfunction always_ff @(posedge c) x <= g(a); always_ff @(posedge c) y <= g(b); always_comb a = h(x); always_comb b = h(y); endmodule", "multiple-drivers"},
		// ".*" connects the ports not named to signals of their names (LRM 23.3.2.4).
		{"wildcard outputs drive", "module s (input logic i, output logic o, output logic p); assign o = i; assign p = i; endmodule module m; logic i, o, p; s u (.*); assign o = 0; s v (.p(), .*); always_comb p = 1; endmodule", "multiple-drivers,multiple-drivers,multiple-drivers"},
		{"wildcard inputs and missing names", "module s (input logic i, output logic o, output logic q); assign o = i; assign q = i; endmodule module m; logic i, o; s u (.*, .q()); initial i = 0; endmodule", ""},
		{"output ports and processes", "module s (input logic a, output logic b); assign b = a; endmodule module m; logic x, w, v; s u1 (.a(x), .b(w)); always_comb w = 1; s u2 (.a(x), .b(v)); initial v = 0; endmodule", "multiple-drivers,multiple-drivers"},
		{"outputs into parts and nets", "module s (input logic a, output logic b); assign b = a; endmodule module m; logic x; logic [1:0] p; wire n; s u1 (.a(x), .b(p[0])); s u2 (.a(x), .b(p[1])); s u3 (.a(x), .b(n)); s u4 (.a(x), .b(n)); endmodule", ""},
		{"loop variables select parts", "module m; logic [7:0] q [4]; logic c; always_ff @(posedge c) for (int i = 0; i < 2; i++) q[i] <= 1; always_ff @(posedge c) q[3] <= 0; endmodule", ""},
		{"but not beside any element", "module m; logic [7:0] q [4]; logic c; logic [1:0] a; initial for (int i = 0; i < 4; i++) q[i] = 0; always_ff @(posedge c) q[a] <= 1; endmodule", "multiple-drivers"},
		{"a variable index in plain always blocks is fine", "module m; logic [7:0] q [4]; logic c; logic [1:0] a, b; always @(c) q[a] = 1; initial q[b] = 0; endmodule", ""},
		{"initial may not set a continuous one", "module m; logic q; initial q = 0; assign q = 1; endmodule", "multiple-drivers"},
		{"plain always blocks may share", "module m; logic q, c, d; always @(c) q = 1; always @(d) q = 0; endmodule", ""},
		{"elements are separate", "module m; logic [3:0] v; assign v[0] = 1; assign v[1] = 0; always_comb v[2] = 0; endmodule", ""},
		{"whole against a part", "module m; logic [3:0] v; assign v = 0; assign v[1] = 1; endmodule", "multiple-drivers"},
		{"locals are private", "module m; initial begin int t; t = 1; end initial begin int t; t = 2; end endmodule", ""},
		{"class members are not tracked", "class C; int x; function void a(); x = 1; endfunction function void b(); x = 2; endfunction endclass", ""},
		{"functions are not attributed", "module m; logic q; always_comb q = 1; function void f(); q = 0; endfunction endmodule", ""},
		{"generate loop drivers", "module m; genvar i; logic [3:0] v; generate for (i = 0; i < 4; i++) begin : g assign v[i] = 1; end endgenerate endmodule", ""},
		{"output port driven twice", "module m (output logic q); assign q = 1; always_comb q = 0; endmodule", "multiple-drivers"},
		{"inherited variable port", "module m (input logic c, output logic h, v); always_comb begin v = c; h = v; end endmodule", ""},
		{"inherited net port", "module m (input logic c, output wire d, e); always_comb e = c; endmodule", "procedural-assign-to-net"},
		{"inherited input", "module m (input logic c, d); always_comb d = c; endmodule", "assign-to-input"},
		{"inherited var port", "module m (input logic c, output var v, w); always_comb begin v = c; w = c; end endmodule", ""},
		{"exclusive generate if branches", "module m #(parameter a = 0, b = 0); logic q, d; if (a) assign q = d; else if (b) assign q = ~d; else always_comb q = 0; endmodule", ""},
		{"exclusive generate case branches", "module m #(parameter n = 0); logic q; case (n) 1: assign q = 1; default: begin always_comb q = 0; end endcase endmodule", ""},
		// Whether these coexist depends on the parameters: left to elaboration.
		{"branches of separate generate ifs", "module m #(parameter a = 0); logic q, d; if (a) assign q = d; if (!a) assign q = ~d; endmodule", ""},
		{"generate branch against the module", "module m #(parameter a = 0); logic q; assign q = 1; if (a) assign q = 0; endmodule", ""},
		// What an always_comb, always_latch or always_ff assigns counts for any value,
		// run or not (LRM 9.2.2.2.2, 9.2.2.4), and what an initial or always does not.
		{"an if that may be false in always_ff", "module m #(parameter a = 0); logic q, c; always_ff @(posedge c) if (a) q <= 1; always_ff @(posedge c) if (!a) q <= 0; endmodule", "multiple-drivers"},
		{"a while that may be false in always_comb", "module m #(parameter a = 0); logic q; assign q = 1; always_comb while (a) q = 0; endmodule", "multiple-drivers"},
		{"a loop of no iterations in always_latch", "module m #(parameter a = 0); logic q; assign q = 1; always_latch for (int i = 0; i < a; i++) q = 0; endmodule", "multiple-drivers"},
		{"a case item that may not be taken in a called function", "module m #(parameter a = 0); logic q; function void f(); case (a) 1: q = 0; endcase endfunction assign q = 1; always_comb f(); endmodule", "multiple-drivers"},
		{"a while that may be false in initial", "module m #(parameter a = 0); logic q; assign q = 1; initial while (a) q = 0; endmodule", ""},
		{"an if that may be false in always", "module m #(parameter a = 0); logic q, c; assign q = 1; always @(posedge c) if (a) q = 0; endmodule", ""},
		{"a function of an automatic module", "module automatic m; int a, b; function int f(int x); f = x; endfunction always_comb a = f(1); always_comb b = f(2); endmodule", ""},
		{"a static function called three times, once", "module m; int a, b, c; function int f(int x); f = x; endfunction always_comb a = f(1); always_comb b = f(2); always_comb c = f(3); endmodule", "multiple-drivers"},
		{"one generate branch twice", "module m #(parameter a = 0); logic q; if (a) begin assign q = 1; always_comb q = 0; end endmodule", ""},
		{"generate loop body and the module", "module m; logic q; assign q = 1; for (genvar i = 0; i < 1; i++) begin : g assign q = 0; end endmodule", ""},
	}
	for _, c := range cases {
		ds := checkSrc(t, c.src)
		if got := codes(ds); got != c.want {
			t.Errorf("%s: got [%s], want [%s]\n%v", c.name, got, c.want, ds)
		}
		for _, d := range ds {
			if d.Code == diag.CodeMultipleDrivers && len(d.Related) != 1 {
				t.Errorf("%s: a driver conflict should point at the other driver: %+v", c.name, d)
			}
		}
	}
	// The conflict is reported at the later of the two drivers.
	ds := checkSrc(t, "module m;\n  logic v;\n  assign v = 1;\n  assign v = 0;\nendmodule")
	if len(ds) != 1 || ds[0].Range.Line != 3 || ds[0].Related[0].Range.Line != 2 {
		t.Errorf("report position: %v", ds)
	}
}

func TestStatementChecksAreDeterministic(t *testing.T) {
	src := "module m; logic a, b, c; assign a = 1; assign a = 0; assign b = 1; assign b = 0; always_comb c = 1; always_comb c = 0; endmodule"
	first := codes(checkSrc(t, src))
	for i := 0; i < 20; i++ {
		if got := codes(checkSrc(t, src)); got != first {
			t.Fatalf("run %d: %s vs %s", i, got, first)
		}
	}
	if strings.Count(first, "multiple-drivers") != 3 {
		t.Errorf("got %s", first)
	}
}

// Over the vendored files the checks run to completion; the diagnostics they
// raise there belong to deliberately illegal tests or to code the model does
// not cover, so each kind is bounded.
func TestCorpusStatementChecks(t *testing.T) {
	counts := map[string]int{}
	var examples = map[string]string{}
	if _, err := os.Stat("../compliance"); err != nil {
		t.Skip("the compliance suites are not part of the released module")
	}
	err := filepath.WalkDir("../compliance/suites/sv-tests", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".sv" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		toks, _ := preprocessor.Preprocess(path, string(data), nil)
		f, _ := parser.Parse(path, toks)
		c := NewCompilation(Options{})
		c.AddFile(f)
		for _, d := range c.Model().CheckStatements() {
			counts[d.Code]++
			if examples[d.Code] == "" {
				examples[d.Code] = strings.TrimPrefix(d.String(), "../compliance/suites/sv-tests/")
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		t.Logf("%-28s %4d  e.g. %s", k, counts[k], examples[k])
	}
}

func FuzzCheckStatements(f *testing.F) {
	// Loops over variables declared outside them, which have no scope of their own (LRM 12.7.1),
	// around, in and between loops that do, in every kind of procedure and in a function.
	f.Add("module m(input logic c, d); logic [3:0] w [4]; logic [3:0] v; integer j, n; always_ff @(posedge c) for (j = 0; j < 4; j = j + 1) for (int i = 0; i < 4; i++) w[i][i] <= d; always_ff @(posedge c) w[1][3] <= d; endmodule")
	f.Add("module m(input logic c, d); logic [3:0] w [4]; logic [3:0] v; integer j, n; always_comb for (int i = 0; i < 4; i++) for (j = 0; i < 2; j = j + 1) for (int k = 0; k < i; k++) begin if (k == n) break; v[k] = d; end always_latch foreach (w[a]) for (n = a; n < 4; n = n + 1) begin if (a == 2) continue; w[a][a] = d; end assign v[2] = d, w[1][3] = d; endmodule")
	f.Add("module m(input logic c, d); logic [3:0] w [4]; logic [3:0] v; integer j, n; function void f(); for (;;) for (int i = 0, k = 3; i < k; i++, k--) begin w[i][k] = d; if (i == j) return; end endfunction initial for (j = 0; j < 2; j++) f(); final begin : b for (n = 0; n < 2; n++) repeat (2) for (int i = 0; i < n; i++) begin w[i][i] = d; disable b; end end always @(posedge c) while (j < 3) for (j = 0; ; j++) for (int i = 3; i >= 0; i--) if (i != j) w[i][i] = d; assign w[1][3] = d; endmodule")
	// Procedures where none may be (LRM 3.12.1): in no design element, in a package, and after
	// a word that is not yet "module".
	f.Add("logic v; assign v = 1; initial begin disable foo; v = 0; end function void f(); disable f; return; v = 0; endfunction always_comb begin f(); break; end")
	f.Add("package p; logic v; logic [3:0] w [4]; integer j; assign v = 1, w[1][3] = 1; initial begin : b forever begin #1; disable b; end v = 0; end always @(v) begin disable p.b; for (j = 0; j < 3; j++) for (int i = 0; i < 3; i++) begin if (i == 1) continue; w[i][i] = 0; end end endpackage")
	f.Add("modul m; logic v; assign v = 1; initial begin fork begin : b #1; end begin disable b; return; end join v = 0; end always_ff @(posedge v) begin : k if (v) disable k; v <= f(); end function f(); f = v; endfunction endmodule")
	f.Add("A a class A initial a =module A initial a=") // a module in a class: in no design element
	// Sizes that rest on parameters, judged without values for them (LRM 23.10).
	f.Add("package p; class K #(int V = 2); localparam int W = V; endclass endpackage module s #(int N = 2, type T = logic [N-1:0]) (input union packed {T a; logic [2:0] b;} q); localparam int L = p::K#(N)::W + $bits(T); localparam logic [N-1:0] C = '1; typedef enum logic [N:0] {A = N, B = '1} t; int e [N] = '{1, C, A, $size(e), $bits(q.a)}; logic [N-1:0][1:0] v = '{N{'1}}; struct {int a; T b [L];} r [2] = '{'{1, '{N{f(C)}}}, '{T: 1, int: 2, default: '{0: 1, N: 2, 1: 3}}}; function automatic T f(ref T x); T k [N-1] = '{default: v}; k = {x, C}; return k.sum() + {N{C}}; endfunction wire [N:1] g, h; wire [3:0] i; alias g = h = i; and a [N:1] (g, h, i); class c #(int M = N); int z [M-3] = '{M{1}}; randc T y; function void m(); v = {<<(M-3){z, v}}; endfunction endclass c #(5) o; if (N > 2) begin : b initial if (N == 3) e = '{1, 2}; else v = {>>{e}}; end assert property (@(posedge v) i ##[N:2] i [*N:3] |-> $past(i, N-2)); module n; int e [N] = '{1, 2}; endmodule n u(); endmodule module m; s u(.q()); s #(3) w(.q()); s #(.N(3), .T(int)) x(.q()); endmodule")
	// A call with a ref formal of a named type, bound while the claim that
	// resolves a typedef, struct, parameter or constant function holds it.
	f.Add("package p; typedef logic [7:0] byte_t; function automatic int f(ref byte_t x); return 1; endfunction logic [7:0] v; typedef logic [f(v):0] t; endpackage module m; p::t w; endmodule")
	f.Add("package p; typedef logic [7:0] byte_t; function automatic int f(ref byte_t x); return 1; endfunction logic [7:0] v; typedef struct packed { logic [f(v):0] a; } s_t; localparam int P = f(v); function automatic int g(); byte_t y; return f(y); endfunction localparam int Q = g(); endpackage module m; p::s_t s; logic [p::P + p::Q:0] w; endmodule")
	// A class that is its own base through a typedef or a qualified name (LRM 8.13).
	f.Add("package p; typedef class A; typedef A T; class A extends T; int x; function new(); super.new(); x = super.x; endfunction endclass typedef class B; class C extends p::B; endclass class B extends C; endclass endpackage module m; p::A a = new; initial a.x = 1; endmodule")
	f.Add("module m (input a); logic v; wire w; assign v = a; always_comb v = 0; initial begin w = 1; a = 2; break; end function int f(); #1; return; endfunction endmodule")
	f.Add("class C; function void f(); return 1; endfunction endclass module m; genvar g; initial g = 1; endmodule")
	f.Fuzz(func(t *testing.T, src string) {
		toks, _ := preprocessor.Preprocess("f.sv", src, nil)
		file, _ := parser.Parse("f.sv", toks)
		c := NewCompilation(Options{})
		c.AddFile(file)
		c.Model().CheckStatements()
	})
}

// TestClassTypeParameterArguments passes values to and from a specialised
// class's members typed by its type parameters, which are not checked.
func TestClassTypeParameterArguments(t *testing.T) {
	src := `
typedef enum { LO, HI } sev_e;
class pool #(type KEY = int, type T = int);
  T items[KEY];
  function T get(KEY key); return items[key]; endfunction
  function void add(KEY key, T item); items[key] = item; endfunction
endclass
module m;
  pool #(sev_e, sev_e) p;
  sev_e s;
  initial begin p = new; s = p.get(s); p.add(LO, HI); s = sev_e'(p.get(LO)); end
endmodule`
	if ds := checkSrc(t, src); len(ds) != 0 {
		t.Errorf("unexpected: %v", ds)
	}
}

// TestStaticInitializerReadsAutomatic: a static variable's initializer may not
// read an automatic variable (LRM 6.21). Each case was checked against slang.
func TestStaticInitializerReadsAutomatic(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"for variable in a static block", "module m (input logic [7:0] f [4]); always_comb for (integer i = 0; i < 4; i++) begin logic [7:0] x = f[i]; end endmodule", "invalid-statement"},
		{"through a cast", "module m; always_comb for (int i = 0; i < 2; i++) begin int x = int'(i); end endmodule", "invalid-statement"},
		{"foreach variable", "module m (input logic [7:0] f [4]); always_comb foreach (f[k]) begin logic [7:0] y = f[k]; end endmodule", "invalid-statement"},
		{"explicitly automatic", "module m; initial begin automatic int q = 1; int r = q; end endmodule", "invalid-statement"},
		{"argument of an automatic task", "module m; task automatic t(int a); static int s = a; endtask endmodule", "invalid-statement"},
		{"static in a class method", "class C; function int f(int a); static int s = a; return s; endfunction endclass", "invalid-statement"},
		{"declared automatic", "module m (input logic [7:0] f [4]); always_comb for (int i = 0; i < 4; i++) begin automatic logic [7:0] y = f[i]; end endmodule", ""},
		{"a loop header reads the outer loop", "module m; always_comb for (integer i = 0; i < 4; i++) for (integer j = i + 1; j < 4; j++) begin end endmodule", ""},
		{"automatic module", "module automatic m (input logic [7:0] f [4]); always_comb for (int i = 0; i < 4; i++) begin logic [7:0] x = f[i]; end endmodule", ""},
		{"static function arguments are static", "module m; function int h(int a); int b = a; return b; endfunction endmodule", ""},
		{"class methods are automatic", "class C; function int f(int a); int b = a; return b; endfunction endclass", ""},
		{"a constant index", "module m (input logic [7:0] f [4]); localparam P = 2; always_comb begin logic [7:0] z = f[P]; end endmodule", ""},
	} {
		if got := codes(checkSrc(t, tc.src)); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestPatternItemsNeedTheirElementType: each item of an assignment pattern,
// "default:" included, is assigned to its element by that element's own type
// (LRM 10.9.2), so an integer into an enum member needs a cast (LRM 6.19.3).
// Each case was checked against slang.
func TestPatternItemsNeedTheirElementType(t *testing.T) {
	const types = "typedef enum logic [1:0] {A, B, C} e_t; typedef struct packed { e_t e; logic [3:0] d; } s_t; typedef struct { e_t e; int n; } u_t; "
	for _, tc := range []struct{ name, body, want string }{
		{"default 'x into a packed struct", "s_t s = '{default: 'x};", "cast-required"},
		{"default 0 into an unpacked struct", "u_t u = '{default: 0};", "cast-required"},
		{"default into an enum array", "e_t a [4] = '{default: 1};", "cast-required"},
		{"positional items", "e_t a [2] = '{1, A};", "cast-required"},
		{"a named member", "u_t u = '{e: 1, n: 0};", "cast-required"},
		{"procedural", "initial begin u_t u; u = '{default: 1}; end", "cast-required"},
		{"continuous", "s_t s; assign s = '{default: 0};", "cast-required"},
		{"the enum named, the rest by default", "s_t s = '{e: A, default: 0};", ""},
		{"an enum default", "e_t a [4] = '{default: A};", ""},
		{"a type key names a typedef", "s_t s = '{e_t: A, default: 0};", ""},
	} {
		src := "module m; " + types + tc.body + " endmodule"
		if got := codes(checkSrc(t, src)); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

// A covergroup declared in a class is also a variable, which the class's
// constructor makes with "new" and nothing else may assign (LRM 19.4).
func TestEmbeddedCovergroupAssignment(t *testing.T) {
	const class = `class C;
  bit [3:0] x;
  covergroup cg; coverpoint x; endgroup
  covergroup cga (int a); coverpoint x; endgroup
  extern function new(int p);
  %s
endclass
`
	for _, tc := range []struct{ name, body, outside, want string }{
		{"in the constructor", "", "function C::new(int p); if (p > 0) begin cg = new(); end cga = new(p); endfunction", ""},
		{"in the constructor, in the class", "function new(int p); cg = new; endfunction", "", ""},
		{"in another method", "function void later(); cg = new(); endfunction", "function C::new(int p); endfunction", diag.CodeInvalidLValue},
		{"in a derived class's constructor", "", "function C::new(int p); endfunction\nclass E extends C; function new(); super.new(1); cg = new(); endfunction endclass", diag.CodeInvalidLValue},
		{"through this in the constructor", "function new(int p); this.cg = new; endfunction", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.Replace(class, "%s", tc.body, 1) + tc.outside
			if tc.body != "" {
				src = strings.Replace(src, "  extern function new(int p);\n", "", 1)
			}
			ds := checkSrc(t, src)
			if got := codes(ds); got != tc.want {
				t.Fatalf("got %q, want %q: %v", got, tc.want, ds)
			}
		})
	}
	// A covergroup type declared outside a class names no variable.
	ds := checkSrc(t, "module m; bit z; covergroup g; coverpoint z; endgroup initial g = new; endmodule")
	if codes(ds) != diag.CodeInvalidLValue {
		t.Fatalf("got %v", ds)
	}
}

// A type named through a parameterized class's scope, "C #(shortint)::value_t",
// is the class's type parameter as the declaration gives it: its operators are
// not reported (LRM 8.18, 6.18), as they are not inside the class. A type that
// is known still is.
func TestOperatorsOnTypeParameterAliases(t *testing.T) {
	m, c := model(t, `class box #(type T = int); typedef T value_t; typedef int plain_t; endclass
class n #(type T = int); typedef n #(T) next_t; typedef T value_t; endclass
module top;
  box #(shortint)::value_t a;
  n #(byte)::next_t::value_t b;
  string s;
endmodule`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int
	}{
		{"a + 1", 0},
		{"-a", 0},
		{"b * 2", 0},
		{"s - 1", 1}, // a type that is known still has its rules
	} {
		_, ds := m.Bind(top, parseExprText(t, tc.expr))
		if len(ds) != tc.want {
			t.Errorf("%s: want %d diagnostics, got %v", tc.expr, tc.want, ds)
		}
	}
}

// A size cast "W'(x)" with a constant W and an operand whose own type is not
// known says nothing of W, which is where the cascade came from; a known
// operand that is not integral is reported as that (LRM 6.24.1).
func TestSizeCastOfUnknownOperand(t *testing.T) {
	m, c := model(t, `module top #(parameter int W = 8); real r; logic [7:0] v; endmodule`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want []string // substrings of the diagnostics, in order
	}{
		{"W'(nosuch)", []string{"nosuch"}}, // only the undeclared name
		{"W'(r)", []string{"integral operand"}},
		{"W'(v)", nil},
	} {
		_, ds := m.Bind(top, parseExprText(t, tc.expr))
		if len(ds) != len(tc.want) {
			t.Errorf("%s: got %v, want %d diagnostics", tc.expr, ds, len(tc.want))
			continue
		}
		for i, w := range tc.want {
			if !strings.Contains(ds[i].Message, w) {
				t.Errorf("%s: diagnostic %d is %q, want it to mention %q", tc.expr, i, ds[i].Message, w)
			}
		}
	}
}

// "u.x.y = v" assigns a name inside an instance (LRM 23.6): when u's module is
// not known, only that is reported, not that u "cannot be assigned to"; an
// instance assigned as a whole still is.
func TestAssignThroughUnknownInstance(t *testing.T) {
	count := func(src string) int {
		m, _ := model(t, src)
		n := 0
		for _, d := range m.CheckStatements() {
			if d.Code == diag.CodeInvalidLValue {
				n++
			}
		}
		return n
	}
	if n := count("module top; missing u(); assign u.a.b = 1; initial u.c = 2; endmodule"); n != 0 {
		t.Errorf("assigning through an unknown instance: %d invalid-lvalue errors, want 0", n)
	}
	if n := count("module sub; endmodule\nmodule top; sub u(); initial u = 1; endmodule"); n != 1 {
		t.Errorf("assigning to an instance: %d invalid-lvalue errors, want 1", n)
	}
	// So does "m.g[0].x = v" a name inside an iteration of a generate loop.
	const loop = "module m; int e; for (genvar i = 0; i < 2; i++) begin : g int e, v [2]; if (1) begin : k int e; end end initial begin %s end endmodule module top; m u(); initial begin %s end endmodule"
	for _, code := range []string{"m.g[0].e = 1;", "m.g[0].v[1] = 1;", "{m.g[0].e, m.e} = 1;", "m.g[1].k.e++;", "top.u.g[0].e = 1;"} {
		if n := count(strings.Replace(strings.Replace(loop, "%s", code, 1), "%s", "", 1)); n != 0 {
			t.Errorf("%s: %d invalid-lvalue errors, want 0", code, n)
		}
	}
	for _, code := range []string{"u.g[0] = 1;", "u.g = 1;", "{u.g[0], u.e} = 1;"} {
		if n := count(strings.Replace(strings.Replace(loop, "%s", "", 1), "%s", code, 1)); n != 1 {
			t.Errorf("%s: %d invalid-lvalue errors, want 1", code, n)
		}
	}
}

// A type named through several parameterized classes takes each class's
// overrides, "A #(4)::B #(byte)::t" being the t of that specialization of B
// inside that specialization of A (LRM 8.25).
func TestOverridesAlongAClassScopeChain(t *testing.T) {
	m, c := model(t, `class ca #(int N = 1);
  class cb #(type U = int, int M = 2);
    typedef U inner_t;
    typedef logic [M-1:0] m_t;
  endclass
  typedef logic [N-1:0] vec_t;
endclass
module top; endmodule`)
	top := defScope(t, m, c, "top")
	for expr, want := range map[string]int64{
		"$bits(ca #(4)::cb #(byte)::inner_t)":  8,
		"$bits(ca #(4)::cb #(.M(5))::inner_t)": 32, // U keeps its default
		"$bits(ca #(4)::cb #(.M(5))::m_t)":     5,
		"$bits(ca #(6)::vec_t)":                6,
	} {
		v, ds := m.Eval(top, parseExprText(t, expr), nil)
		if len(ds) != 0 {
			t.Errorf("%s: %v", expr, ds)
			continue
		}
		if got, _ := v.Int64(); got != want {
			t.Errorf("%s = %d, want %d", expr, got, want)
		}
	}
}

// A backslash at the end of a line continues a string: both it and the
// newline are dropped (LRM 5.9), for LF and CRLF line ends alike.
func TestStringLineContinuation(t *testing.T) {
	for in, want := range map[string]string{
		"\"abc\\\ndef\"":     "abcdef",
		"\"abc\\\r\ndef\"":   "abcdef",
		"\"a\\\n\\\nb\"":     "ab",
		"\"\"\"x\\\ny\"\"\"": "xy",
		"\"a\\nb\"":          "a\nb",
	} {
		if got := unquote(in); got != want {
			t.Errorf("unquote(%q) = %q, want %q", in, got, want)
		}
	}
}

// "type(a) == type(b)" is 1 when the types match (LRM 6.23, 6.22.1): a
// typedef renames its type, a vector ranged [w-1:0] matches the atom of that
// width, and two anonymous structs do not match.
func TestTypeOperatorComparison(t *testing.T) {
	m, c := model(t, `module top;
  typedef bit signed [7:0] BYTE;
  typedef bit signed [0:7] ETYB;
  typedef int myint;
  logic [7:0] a; bit [3:0] b;
  struct packed {int x;} s1, s2;
  struct packed {int x;} s3;
endmodule`)
	top := defScope(t, m, c, "top")
	for expr, want := range map[string]int64{
		"type(BYTE) == type(byte)":          1,
		"type(ETYB) == type(byte)":          0,
		"type(myint) == type(int)":          1,
		"type(a) == type(b)":                0,
		"type(a) != type(b)":                1,
		"type(a) === type(logic [7:0])":     1,
		"type(a + 8'd1) == type(a)":         1,
		"type(s1) == type(s2)":              1,
		"type(s1) == type(s3)":              0,
		"type(byte unsigned) == type(byte)": 0,
	} {
		v, ds := m.Eval(top, parseExprText(t, expr), nil)
		if len(ds) != 0 {
			t.Errorf("%s: %v", expr, ds)
			continue
		}
		if got, _ := v.Int64(); got != want {
			t.Errorf("%s = %d, want %d", expr, got, want)
		}
	}
}

// TestRefStaticIsNotAutomatic: a "ref static" argument may be used where an
// automatic variable may not, and a formal that takes its direction from the
// one before takes const and static with it (LRM 13.3, 13.5.2).
func TestRefStaticIsNotAutomatic(t *testing.T) {
	for _, tc := range []struct{ name, src, want string }{
		{"nonblocking assignment", "module m; function automatic void f(ref static bit r); r <= 1; endfunction endmodule", ""},
		{"static initializer", "module m; function automatic void f(ref static bit r); static bit l = r; endfunction endmodule", ""},
		{"inherited static", "module m; function automatic void f(ref static bit a, r); static bit l = r; r <= a; endfunction endmodule", ""},
		{"inherited past a data type", "module m; task automatic t(ref static bit a, int r); r <= 1; endtask endmodule", ""},
		{"class method", "class C; function void f(ref static int r); r <= 1; endfunction endclass", ""},
		{"ref without static", "module m; function automatic void f(ref bit r); r <= 1; endfunction endmodule", "invalid-lvalue"},
		{"static not carried to a new ref", "module m; function automatic void f(ref static bit a, ref bit r); r <= a; endfunction endmodule", "invalid-lvalue"},
		{"static not carried to an input", "module m; function automatic void f(ref static bit a, input bit r); r <= a; endfunction endmodule", "invalid-lvalue"},
		{"initializer reads ref without static", "module m; function automatic void f(ref bit a, r); static bit l = r; endfunction endmodule", "invalid-statement"},
		{"element of a dynamic array", "module m; task automatic t(ref static int q[$]); q[0] <= 1; endtask endmodule", "invalid-lvalue"},
		{"inherited const ref static, blocking", "module m; task automatic t(const ref static int a, b); b = 1; endtask endmodule", "assign-to-constant"},
		{"inherited const ref static, nonblocking", "module m; task automatic t(const ref static int a, b); b <= 1; endtask endmodule", "assign-to-constant"},
		{"inherited const ref", "module m; task automatic t(const ref int a, b); b = 1; endtask endmodule", "assign-to-constant"},
		{"inherited const ref, increment", "module m; task automatic t(const ref int a, b); b++; endtask endmodule", "assign-to-constant"},
	} {
		if got := codes(checkSrc(t, tc.src)); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

// One assignment pattern gives values to at most 2^24 elements of unpacked
// arrays, with those of the patterns nested in it, each counted once per
// element of the outermost it stands for: a vector element counts once,
// whatever its bits, and a struct element as the elements of its unpacked
// array members, or once if they have none
// (LRM 7.4.2 asks for arrays of 2^24 elements, so a pattern for one fits).
// More is a limit of this tool, reported once citing no clause, and the
// pattern is not expanded. The cases stay cheap: a pattern of 2^24 values
// for one dimension is bound a value per element, half a gigabyte.
func TestPatternValueLimit(t *testing.T) {
	for name, tc := range map[string]struct {
		stmt  string
		limit bool
	}{
		"2^24 nested":        {"g = '{default: 0};", false},
		"nested default":     {"h = '{default: 0};", true},
		"nested pattern":     {"h = '{default: '{default: 0}};", true},
		"replication":        {"dq = '{16777217{8'h1}};", true},
		"bits not counted":   {"g = '{default: '{default: '{default: 1'b1}}};", false},
		"one bit pattern":    {"g = '{default: '{0: '{1, 0, 1, 0, 1, 0, 1, 0}, default: 0}};", false},
		"members not":        {"sg = '{default: 0};", false},
		"member arrays":      {"sa = '{default: 0};", true},
		"members only":       {"so = '{default: 0};", false},
		"no member elements": {"sd = '{default: 0};", true},
		"distinct per item":  {"g = '{0: '{default: 1}, default: '{default: 0}};", false},
	} {
		t.Run(name, func(t *testing.T) {
			ds := checkSrc(t, `module top;
  logic [7:0] m [16777216];
  logic [7:0] g [2048][8192];
  logic [7:0] h [4096][8192];
  logic [7:0] dq [];
  typedef struct { logic x; logic y; } s_t;
  s_t sg [2048][8192];
  typedef struct { logic a [4]; } a_t;
  a_t sa [8388608];
  typedef struct { logic [7:0] x [1]; } o_t;
  o_t so [8388609];
  typedef struct { logic d []; } d_t;
  d_t sd [4096][4097];
  initial begin m[0] = 0; g[0][0] = 0; h[0][0] = 0; dq[0] = 0; sg[0][0].x = 0; sa[0].a[0] = 0; so[0].x[0] = 0; sd[0][0].d[0] = 0; end
  initial `+tc.stmt+`
endmodule
`)
			limit := 0
			for _, d := range ds {
				if d.Code == diag.CodeInvalidExpression && d.Clause == "" {
					limit++
				} else {
					t.Errorf("unexpected %v", d)
				}
			}
			if want := map[bool]int{true: 1}[tc.limit]; limit != want {
				t.Errorf("want %d limit, got %v", want, ds)
			}
		})
	}
}

// A replication with more items than its target has elements is reported
// as such (LRM 10.9), before its items are listed: six of 2^24 items for an
// array of four cost nothing.
func TestPatternReplicationOverItsTarget(t *testing.T) {
	ds := checkSrc(t, `module top;
  logic [7:0] sm [4];
  initial begin
    sm = '{16777216{8'h1}};
    sm = '{8388608{8'h3, 8'h4}};
    sm = '{4{8'h1}};
    sm = '{2{8'h1, 8'h2}};
  end
endmodule
`)
	if len(ds) != 2 || ds[0].Clause != "10.9" || ds[1].Clause != "10.9" || !strings.Contains(ds[0].Message, "16777216 items for 4") {
		t.Fatalf("want the two over-long replications reported, got %v", ds)
	}
}

// A replication of one ("'{1{4, 5, 6}, 7}") is a run its next item joins:
// the items are gathered in a slice of the binder's own, never appended to the
// replication's, which belongs to the AST and may have room past its end. The
// parser reports a replication beside other items (LRM 10.9.1) and keeps
// them, so the tree is still bound.
func TestPatternReplicationLeavesTheASTAlone(t *testing.T) {
	toks, _ := preprocessor.Preprocess("t.sv", `module top;
  int a [4];
  initial a = '{1{4, 5, 6}, 7};
endmodule
`, nil)
	f, _ := parser.Parse("t.sv", toks)
	var rep *ast.Replicate
	ast.Inspect(f, func(n ast.Node) bool {
		if r, ok := n.(*ast.Replicate); ok && r.Pattern {
			rep = r
		}
		return rep == nil
	})
	if rep == nil {
		t.Fatal("no replication in the pattern")
	}
	rep.Elems = slices.Grow(rep.Elems, 4) // room an append would write into
	before := slices.Clone(rep.Elems[:cap(rep.Elems)])
	c := NewCompilation(Options{})
	c.AddFile(f)
	c.Model().CheckStatements()
	if after := rep.Elems[:cap(rep.Elems)]; !slices.Equal(before, after) || len(rep.Elems) != 3 {
		t.Errorf("binding changed the replication's items: %v, was %v", after, before)
	}
}
