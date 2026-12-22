package sema

import "testing"

// The random variable, constraint and randomize rules of LRM chapter 18.
func TestRandomizationRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"rand and randc", "module m; class C; rand randc int a; endclass endmodule", "class-rule"},
		{"randc of a real", "module m; class C; randc real r; endclass endmodule", "class-rule"},
		{"rand outside a class", "module m; rand int a; endmodule", "class-rule"},
		{"rand in a struct", "module m; typedef struct { rand bit i; randc int b; } s_t; endmodule", ""},
		{"constraint outside a class", "module m; int a; constraint c { a > 0; } endmodule", "class-rule"},
		{"external constraint without a prototype", "module m; class C; rand int a; endclass constraint C::c { a > 0; } endmodule", "class-rule"},
		{"implicit prototype is not an error", "module m; class C; rand int a; constraint c; endclass endmodule", ""},
		{"disable soft of a plain variable", "module m; class C; int n; constraint c { disable soft n; } endclass endmodule", "class-rule"},
		{"solve before a plain variable", "module m; class C; int n; rand bit s; constraint c { solve n before s; } endclass endmodule", "class-rule"},
		{"real antecedent (18.5.5)", "module m; class C; real r; rand int b; constraint c { r -> b == 1; } endclass endmodule", ""},
		{"unique of a real and a vector", "module m; class C; rand bit [3:0] a; rand real r; constraint u { unique {a, r}; } endclass endmodule", "class-rule"},
		{"real dist weight", "module m; class C; rand int a; constraint c { a dist { 1 := 1.5 }; } endclass endmodule", "class-rule"},
		{"foreach with too many variables", "module m; class C; rand int a [4]; constraint c { foreach (a[i, j]) a[i] > 0; } endclass endmodule", "class-rule"},
		{"foreach over two dimensions", "module m; class C; rand int a [4][2]; constraint c { foreach (a[i, j]) a[i][j] > 0; } endclass endmodule", ""},
		{"task in a constraint", "module m; class C; rand int a; task t; endtask constraint c { t(); } endclass endmodule", "class-rule"},
		{"function with an output", "module m; class C; rand int a; function int f(output int o); o = 1; return 1; endfunction constraint c { a == f(a); } endclass endmodule", "class-rule"},
		{"pre_randomize with a value", "module m; class C; function int pre_randomize(); return 0; endfunction endclass endmodule", "class-rule"},
		{"randomize of a non-member", "module m; class C; rand int a; endclass int o; C c; initial void'(c.randomize(o)); endmodule", "invalid-expression"},
		{"randomize of a member", "module m; class C; rand int a; endclass C c; initial void'(c.randomize(a)); endmodule", ""},
		{"rand_mode of a plain property", "module m; class C; int n; endclass C c; initial c.n.rand_mode(0); endmodule", "invalid-expression"},
		{"rand_mode with two arguments", "module m; class C; rand int a; endclass C c; initial c.a.rand_mode(0, 1); endmodule", "argument-count"},
		{"rand_mode assigned", "module m; class C; rand int a; endclass C c; initial c.a.rand_mode = 1; endmodule", "invalid-lvalue"},
		{"restricted constraint, unlisted member", "module m; class C; rand int y; int zz; endclass C c; int ok; initial ok = c.randomize() with (y) { y == zz; }; endmodule", "undeclared-identifier"},
		{"restricted constraint, listed and local names; with () is unrestricted", "module m; class C; rand int y, w; endclass C c; int ok, lim; initial begin ok = c.randomize() with (y, w) { y < w; w < lim; }; ok = c.randomize() with () { w > 0; }; end endmodule", ""},
		{"struct member named rand_mode", "module m; typedef struct { int rand_mode, constraint_mode; } s_t; s_t s; initial begin s.rand_mode = 1; s.constraint_mode = 2; end endmodule", ""},
		{"srandom without a seed", "module m; class C; endclass C c; initial c.srandom(); endmodule", "argument-count"},
		{"urandom_range arity", "module m; int n; initial n = $urandom_range(1, 2, 3); endmodule", "argument-count"},
		{"randcase real weight", "module m; int a; initial randcase 1.5: a = 1; endcase endmodule", "invalid-expression"},
		{"randsequence argument count", "module m; initial randsequence (s) s : a(1, 2); a(int x) : { }; endsequence endmodule", "argument-count"},
		{"std::randomize of a literal", "module m; int ok; initial ok = std::randomize(5); endmodule", "invalid-expression"},
		{"std::randomize of a variable", "module m; int ok, v; initial ok = std::randomize(v); endmodule", ""},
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
