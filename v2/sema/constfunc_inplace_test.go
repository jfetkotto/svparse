package sema

import "testing"

// A constant function writes the arrays it alone holds in place, and copies
// any that may be shared, so a store never shows through another value.
func TestConstantFunctionInPlaceStores(t *testing.T) {
	m, c := model(t, `
module top;
  typedef struct { int a; int b; } e_t;
  localparam int P [3] = '{1, 2, 3};
  function automatic int big_fill();
    int a [20000];
    for (int i = 0; i < 20000; i++) a[i] = i;
    return a[19999] - a[1];
  endfunction
  function automatic int copy_then_write();
    int a [3] = '{1, 2, 3};
    int b [3];
    a[0] = 10;
    b = a;
    a[1] = 20;
    b[2] = 30;
    return a[1] * 100 + a[2] * 10 + b[1] + b[2] * 1000;
  endfunction
  function automatic int ternary_alias(bit s);
    int a [2] = '{1, 2};
    int b [2] = '{3, 4};
    int x [2];
    a[0] = 5;
    x = s ? a : b;
    x[0] = 9;
    return a[0] * 10 + x[0];
  endfunction
  function automatic int element_alias();
    e_t arr [2] = '{'{a:1, b:2}, '{a:3, b:4}};
    e_t s;
    arr[0].a = 7;
    s = arr[0];
    arr[0].a = 8;
    s.b = 9;
    return arr[0].a * 1000 + arr[0].b * 100 + s.a * 10 + s.b;
  endfunction
  function automatic int ident(int v [3]);
    return v[0];
  endfunction
  function automatic int arg_alias();
    int a [3] = P;
    a[0] = 4;
    a[1] = ident(a);
    a[0] = 5;
    return ident(a) * 10 + a[1];
  endfunction
  function automatic int param_unchanged();
    int a [3] = P;
    a[0] = 100;
    return a[0] + P[0];
  endfunction
endmodule
`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct{ expr, want string }{
		{"big_fill()", "32'sh00004e1e"},        // 19999 - 1
		{"copy_then_write()", "32'sh00007d20"}, // 2000 + 30 + 2 + 30000
		{"ternary_alias(1)", "32'sh0000003b"},  // 5*10 + 9
		{"element_alias()", "32'sh00002057"},   // 8000 + 200 + 70 + 9
		{"arg_alias()", "32'sh00000036"},       // 5*10 + 4
		{"param_unchanged()", "32'sh00000065"}, // 100 + 1
		{"P[0]", "32'sh00000001"},
	} {
		got, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if len(ds) != 0 {
			t.Errorf("%s: diagnostics %v", tc.expr, ds)
			continue
		}
		if got.Kind != ConstInt || got.Int.String() != tc.want {
			t.Errorf("%s = %v, want %s", tc.expr, got, tc.want)
		}
	}
}
