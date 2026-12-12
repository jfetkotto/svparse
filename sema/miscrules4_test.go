package sema

import "testing"

// Rules of LRM clauses 6.18, 6.21, 13.5.3 and 23.11.
func TestTypedefBindAndLifetimeRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"forward kind", "module m; typedef enum e_t; typedef struct { int x; } e_t; endmodule", "invalid-type"},
		{"forward kind ok", "module m; typedef enum e_t; typedef enum { A, B } e_t; endmodule", ""},
		{"typedef used first", "module m; t x; typedef int t; endmodule", "undeclared-identifier"},
		{"forward then used", "module m; typedef t; t x; typedef int t; endmodule", ""},
		{"typedef in a method", "module m; class c; function void f(); t x; endfunction typedef int t; endclass endmodule", ""},
		{"automatic variable by name", "module m; task automatic t; int count = 0; endtask initial $display(t.count); endmodule", "invalid-expression"},
		{"string default number", "module m; function int g(string a = 5); return 0; endfunction endmodule", "incompatible-types"},
		{"string default string", "module m; function int g(string a = \"x\"); return 0; endfunction endmodule", ""},
		{"bind clash", "module target; logic e; endmodule module extra; endmodule bind target extra e ();", "duplicate-declaration"},
		{"bind", "module target; logic e; endmodule module extra; endmodule bind target extra x ();", ""},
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
