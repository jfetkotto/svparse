package sema

import "testing"

// Procedural statement rules of LRM chapter 12.
func TestProceduralRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"struct condition", "module m; struct { int a; } s; int a; initial if (s) a = 1; endmodule", "invalid-expression"},
		{"integer condition", "module m; int s, a; initial if (s) a = 1; endmodule", ""},
		{"unknown tag", "module m; typedef union tagged { int I; } u_t; u_t u; int r; initial if (u matches tagged Q) r = 1; endmodule", "invalid-expression"},
		{"known tag", "module m; typedef union tagged { int I; } u_t; u_t u; int r; initial if (u matches tagged I) r = 1; endmodule", ""},
		{"struct pattern arity", "module m; typedef struct { int a; int b; } s_t; s_t s; int r; initial if (s matches '{.p}) r = 1; endmodule", "invalid-expression"},
		{"assigned loop variable", "module m; int a [4]; initial foreach (a[i]) i = 0; endmodule", "assign-to-constant"},
		{"foreach of a scalar", "module m; int a; initial foreach (a[i]) ; endmodule", "class-rule"},
		{"foreach too many variables", "module m; int a [4]; initial foreach (a[i, j]) ; endmodule", "class-rule"},
		{"foreach variable named as the array", "module m; int a [4]; initial foreach (a[a]) ; endmodule", "class-rule"},
		{"foreach of a vector", "module m; logic [7:0] v; initial foreach (v[i]) ; endmodule", ""},
		{"foreach of a matrix", "module m; int a [4][2]; initial foreach (a[i, j]) ; endmodule", ""},
		{"break in a fork", "module m; initial while (1) fork break; join endmodule", "break-outside-loop"},
		{"break in a loop", "module m; initial while (1) break; endmodule", ""},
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

// Procedure and subroutine rules of LRM chapters 9 and 13.
func TestProcedureAndSubroutineRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"initial in a package", "package p; int x; initial x = 1; endpackage", "invalid-statement"},
		{"always_comb with wait", "module m; logic a, y; always_comb begin wait (a); y = a; end endmodule", "invalid-statement"},
		{"always_comb with a delay", "module m; logic a, y; always_comb begin #1 y = a; end endmodule", "invalid-statement"},
		{"always_ff with a delay", "module m; logic clk, d, q; always_ff @(posedge clk) begin #1 q <= d; end endmodule", "invalid-statement"},
		{"always_ff with a nonblocking delay", "module m; logic clk, d, q; always_ff @(posedge clk) q <= #1 d; endmodule", ""},
		{"always_comb with a nonblocking delay", "module m; logic a, y; always_comb y <= #1 a; endmodule", ""},
		{"always_latch with a nonblocking delay", "module m; logic e, a, y; always_latch if (e) y <= #1 a; endmodule", ""},
		{"always_comb with a nonblocking event control", "module m; logic c, a, y; always_comb y <= @(posedge c) a; endmodule", ""},
		{"always_ff with a blocking intra-assignment delay", "module m; logic clk, d, q; always_ff @(posedge clk) q = #1 d; endmodule", "invalid-statement"},
		{"always_comb with a blocking intra-assignment delay", "module m; logic a, y; always_comb y = #1 a; endmodule", "invalid-statement"},
		{"always_ff with a second event control", "module m; logic clk, d, q; always_ff @(posedge clk) q <= @(negedge clk) d; endmodule", "invalid-statement"},
		{"final with a nonblocking delay", "module m; logic d, q; final q <= #1 d; endmodule", "invalid-statement"},
		{"always_ff without an event", "module m; logic d, q; always_ff q <= d; endmodule", "invalid-statement"},
		{"always_ff", "module m; logic clk, d, q; always_ff @(posedge clk) q <= d; endmodule", ""},
		{"final with a delay", "module m; final begin #1 $display(\"x\"); end endmodule", "invalid-statement"},
		{"final with an event", "module m; logic clk; final begin @(posedge clk); end endmodule", "invalid-statement"},
		{"end label without a begin label", "module m; initial begin end : a endmodule", "invalid-statement"},
		{"end label after a statement label", "module m; initial name: begin end : name endmodule", ""},
		{"disable of a variable", "module m; int x; initial disable x; endmodule", "invalid-statement"},
		{"process new", "module m; process p; initial p = new; endmodule", "class-rule"},
		{"process method", "module m; process p; initial p.pause(); endmodule", "invalid-expression"},
		{"process self", "module m; process p; initial p = process::self(); endmodule", ""},
		{"ref in a static task", "module m; task t(ref int a); endtask endmodule", "invalid-statement"},
		{"ref in an automatic task", "module m; task automatic t(ref int a); endtask endmodule", ""},
		{"const ref assigned", "module m; task automatic t(const ref int a); a = 1; endtask endmodule", "assign-to-constant"},
		{"function calls a task", "module m; task t; #1; endtask function void f(); t(); endfunction endmodule", "invalid-statement"},
		{"output given a constant", "module m; function void f(output int b); b = 1; endfunction initial f(5); endmodule", "invalid-expression"},
		{"ref given a constant", "module m; function automatic void f(ref int a); a = 1; endfunction initial f(5); endmodule", "invalid-expression"},
		{"ref given a net", "module m; wire w; function automatic void f(ref logic a); endfunction initial f(w); endmodule", "invalid-expression"},
		{"non-void function without parentheses", "module m; function int f(); return 1; endfunction int n; initial n = f; endmodule", "invalid-expression"},
		{"export of an unknown function", "module m; export \"DPI-C\" function nosuch; endmodule", "undeclared-identifier"},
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
