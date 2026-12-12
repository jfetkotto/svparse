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
