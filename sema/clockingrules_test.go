package sema

import "testing"

// Clocking block rules of LRM chapter 14.
func TestClockingRules(t *testing.T) {
	const hdr = "module m (input logic clk, rst); logic a, b; "
	cases := []struct {
		name, body, want string
	}{
		{"cycle delay without a default", "initial ##1;", "invalid-type"},
		{"cycle delay with a default", "default clocking @(posedge clk); endclocking initial ##1;", ""},
		{"unknown default clocking", "default clocking nosuch;", "invalid-type"},
		{"default clocking by name", "clocking c @(posedge clk); endclocking default clocking c;", ""},
		{"two default clockings", "default clocking c1 @(posedge clk); endclocking default clocking c2 @(negedge clk); endclocking", "invalid-type"},
		{"two default disables", "default disable iff rst; default disable iff !rst;", "invalid-type"},
		{"two global clockings", "global clocking g1 @(posedge clk); endclocking global clocking g2 @(negedge clk); endclocking", "invalid-type"},
		{"blocking drive", "clocking cb @(posedge clk); output a; endclocking initial cb.a = 1;", "invalid-type"},
		{"nonblocking drive", "clocking cb @(posedge clk); output a; endclocking initial cb.a <= 1;", ""},
		{"continuous drive", "clocking cb @(posedge clk); output a; endclocking assign cb.a = b;", "invalid-type"},
		{"drive of an input", "clocking cb @(posedge clk); input a; endclocking initial cb.a <= 1;", "invalid-type"},
		{"clocking without an event", "clocking cb; input a; endclocking", "invalid-type"},
		{"negative skew", "clocking cb @(posedge clk); input #(-1) a; endclocking", "invalid-type"},
		{"positive skew", "clocking cb @(posedge clk); input #1 a; endclocking", ""},
		{"output expression", "clocking cb @(posedge clk); output o = a + b; endclocking", "invalid-type"},
		{"unknown clockvar", "clocking cb @(posedge clk); input a; endclocking int n; initial n = cb.nosuch;", "invalid-type"},
		{"known clockvar", "clocking cb @(posedge clk); input a; endclocking int n; initial n = cb.a;", ""},
		// The head of "cb.x" is looked up: a nearer declaration hides the
		// clocking block (LRM 23.9).
		{"hidden by a task variable", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking task automatic t; s_t cb; cb.x = 1; endtask", ""},
		{"hidden by an argument", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking function automatic logic f(s_t cb); return cb.x; endfunction", ""},
		{"hidden by a class property", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking class C; s_t cb; function void g; cb.x = 1; endfunction endclass", ""},
		{"hidden by an inherited property", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking class C; s_t cb; endclass class D extends C; function void g; cb.x = 1; endfunction endclass", ""},
		{"hidden in a generate block", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking if (1) begin : g s_t cb; initial cb.x = 1; end", ""},
		{"hidden in one task only", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking int n; task automatic t1; s_t cb; cb.x = 1; endtask task automatic t2; n = cb.x; endtask", "invalid-type"},
		{"blocking drive beside a hidden one", "typedef struct { logic a; } s_t; clocking cb @(posedge clk); output a; endclocking task automatic t1; s_t cb; cb.a = 1; endtask task automatic t2; cb.a = 1; endtask", "invalid-type"},
		{"unknown clockvar in a generate block", "if (1) begin : g clocking cb @(posedge clk); input a; endclocking int n; initial n = cb.nosuch; end", "invalid-type"},
		{"unknown clockvar in a continuous assignment", "clocking cb @(posedge clk); input a; endclocking wire w; assign w = cb.nosuch;", "invalid-type"},
		{"hidden in a checker", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking checker c1(logic e); s_t cb; always_ff @(posedge clk) cb.x <= e; endchecker", ""},
		{"unknown clockvar in a checker", "clocking cb @(posedge clk); input a; endclocking checker c1(logic e); logic r; always_ff @(posedge clk) r <= cb.nosuch; endchecker", "invalid-type"},
		{"checker function local hides only in the function", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking checker c1(logic e); function automatic logic f(); s_t cb; return cb.x; endfunction logic r; always_ff @(posedge clk) r <= cb.nosuch; endchecker", "invalid-type"},
		{"class property in an inline constraint", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking class C; rand s_t cb; endclass C c; int ok; initial ok = c.randomize() with { cb.x == 1; };", ""},
		{"unknown clockvar in an inline constraint", "clocking cb @(posedge clk); input a; endclocking class C; rand logic y; endclass C c; int ok; initial ok = c.randomize() with { y == cb.nosuch; };", "invalid-type"},
		{"iterator hides in a with clause", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking s_t q[$], r[$]; initial r = q.find(cb) with (cb.x == 1);", ""},
		{"default iterator hides in a with clause", "typedef struct { logic x; } s_t; clocking item @(posedge clk); input a; endclocking s_t q[$]; int r[$]; initial r = q.find_index with (item.index > 0 && item.x);", ""},
		{"local:: in an inline constraint", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking class C; rand s_t cb; endclass C c; int ok; initial ok = c.randomize() with { cb.x == local::cb.nosuch; };", "invalid-type"},
		{"checker generate block hides only inside it", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking checker c1(logic e); logic r1, r2; if (1) begin : g s_t cb; always_ff @(posedge e) r1 <= cb.x; end always_ff @(posedge e) r2 <= cb.nosuch; endchecker", "invalid-type"},
		{"checker generate region item hides", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking checker c1(logic e); generate s_t cb; endgenerate logic r; always_ff @(posedge e) r <= cb.x; endchecker", ""},
		{"restricted constraint block", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking class C; rand int y; s_t cb; endclass C c; int ok; initial ok = c.randomize() with (y) { y == cb.nosuch; };", "invalid-type"},
		{"escaped clocking name", "clocking \\cb  @(posedge clk); input a; endclocking int n; initial n = cb.a;", ""},
		{"unknown in a gate terminal", "wire w; clocking cb @(posedge clk); input a; endclocking and g(w, cb.nosuch, a);", "invalid-type"},
		{"unknown in a gate delay", "wire w; clocking cb @(posedge clk); input a; endclocking buf #(cb.nosuch) g(w, a);", "invalid-type"},
		{"unknown in a timing check", "clocking cb @(posedge clk); input a; endclocking specify $setup(cb.nosuch, posedge clk, 1); endspecify", "invalid-type"},
		{"checker item hides only after its declaration", "typedef struct { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking checker c1; logic r; always_ff @(posedge clk) r <= cb.x; s_t cb; endchecker", "invalid-type"},
		{"item in a covergroup outside a with clause", "clocking item @(posedge clk); input a; endclocking covergroup cg @(posedge clk); coverpoint a { bins b[] = {[0:1]} with (item > 0); } coverpoint item.nosuch; endgroup cg g = new;", "invalid-type"},
		{"list on a scope randomize hides nothing", "clocking cb @(posedge clk); input a; endclocking int x, ok; initial ok = randomize(x) with (cb) { x < cb.nope; };", "invalid-type"},
		{"continuous drive of a missing clockvar is reported once", "clocking cb @(posedge clk); input a; endclocking assign cb.nope = 1;", "invalid-lvalue,invalid-type"},
		{"index of a continuous drive is checked", "logic [3:0] o; clocking cb @(posedge clk); output o; endclocking assign cb.o[cb.nope] = 1;", "invalid-type"},
		{"production value hides in its rule", "typedef struct packed { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking initial randsequence(main) main : cb { b = cb.x; } ; s_t cb : { return '0; } ; endsequence", ""},
		{"production value hides only in its rule", "typedef struct packed { logic x; } s_t; clocking cb @(posedge clk); input a; endclocking initial randsequence(main) main : one cb ; one : { b = cb.nope; } ; s_t cb : { return '0; } ; endsequence", "invalid-type"},
		{"void production hides nothing", "clocking cb @(posedge clk); input a; endclocking initial randsequence(main) main : cb { b = cb.nope; } ; void cb : { b = 0; } ; endsequence", "invalid-type"},
		{"item in a bin's with clause", "typedef struct packed { logic x; } s_t; clocking item @(posedge clk); input a; endclocking s_t v; covergroup cg @(posedge clk); coverpoint v { bins b[] = {[0:1]} with (item.x); } endgroup cg g = new;", ""},
	}
	for _, c := range cases {
		src := hdr + c.body + " endmodule"
		got := codes(checkSrc(t, src))
		if ds := checkNames(t, src); len(ds) > 0 {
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
