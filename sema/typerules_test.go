package sema

import "testing"

// The shapes of data types and the built-in array methods (LRM 7.2 to 7.12).
func TestDataTypeRules(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"empty struct", "module m; struct { } s; endmodule", "invalid-type"},
		{"packed struct of reals", "module m; struct packed { real r; } s; endmodule", "invalid-type"},
		{"packed struct of an unpacked array", "module m; struct packed { int a [2]; } s; endmodule", "invalid-type"},
		{"packed struct of vectors", "module m; struct packed { logic [3:0] a; bit b; } s; endmodule", ""},
		{"unpacked struct of reals", "module m; struct { real r; string t; } s; endmodule", ""},
		{"packed union widths differ", "module m; typedef union packed { logic [7:0] a; logic [3:0] b; } u_t; endmodule", "invalid-type"},
		{"packed union widths agree", "module m; typedef union packed { logic [7:0] a; bit [7:0] b; } u_t; endmodule", ""},
		{"tagged packed union", "module m; typedef union tagged packed { logic [7:0] a; logic [3:0] b; } u_t; endmodule", ""},
		{"packed array of a real typedef", "module m; typedef real r_t; r_t [3:0] a; endmodule", "invalid-type"},
		{"packed dimension without a range", "module m; logic [] d; endmodule", "invalid-type"},
		{"index by real", "module m; int a [real]; endmodule", "invalid-type"},
		{"index by class and string", "module m; class C; endclass int a [C]; int b [string]; int c [int]; endmodule", ""},
		{"negative queue bound", "module m; int q [$:-1]; endmodule", "invalid-type"},
		{"negative size by local parameter", "module m; localparam int N = -2; int a [N]; endmodule", "invalid-type"},
		{"size by an overridable parameter is left alone", "module m #(parameter int N = -2); int a [N]; endmodule", ""},
		{"too many selects", "module m; int a [4]; int x; initial x = a[1][2][3]; endmodule", "invalid-expression"},
		{"selects of a vector element", "module m; logic [3:0][7:0] v; logic x; initial x = v[1][2]; endmodule", ""},
		{"new[] on a fixed array", "module m; int a [4]; initial a = new[4]; endmodule", "class-rule"},
		{"new[] on a dynamic array", "module m; int a []; initial a = new[4]; endmodule", ""},
		{"string index with an integer", "module m; int a [string]; initial a[5] = 1; endmodule", "invalid-expression"},
		{"string index with a literal", "module m; int a [string]; initial a[\"k\"] = 1; endmodule", ""},
		{"positional associative literal", "module m; int a [string] = '{1, 2, 3}; endmodule", "incompatible-types"},
		{"queue insert arguments", "module m; int q [$]; initial q.insert(0); endmodule", "argument-count"},
		{"queue pop with an argument", "module m; int q [$]; int n; initial n = q.pop_front(1); endmodule", "argument-count"},
		{"queue push of the right type", "module m; int q [$]; initial begin q.push_back(1); q.push_front(2); q.insert(0, 3); end endmodule", ""},
		{"find without with", "module m; int a [] = '{1, 2}; int q [$]; initial q = a.find(); endmodule", "invalid-expression"},
		{"reverse with a with clause", "module m; int a [] = '{1, 2}; initial a.reverse with (item); endmodule", "invalid-expression"},
		{"associative num with an argument", "module m; int a [int]; int n; initial n = a.num(1); endmodule", "argument-count"},
		{"associative exists without one", "module m; int a [int]; int n; initial n = a.exists(); endmodule", "argument-count"},
		{"first of a constant", "module m; int a [int]; int n; initial n = a.first(5); endmodule", "invalid-expression"},
		{"first of a variable", "module m; int a [int]; int k; int n; initial n = a.first(k); endmodule", ""},
		{"too many arguments to $size", "module m; logic [7:0] v; localparam int X = $size(v, 1, 2); endmodule", "argument-count"},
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
