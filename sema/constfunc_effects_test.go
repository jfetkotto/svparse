package sema

import "testing"

// Methods that change a variable run where they appear in an expression,
// left to right, and not at all in a branch that && || ?: skip.
func TestConstantFunctionEffectsInExpressions(t *testing.T) {
	m, c := model(t, `
module top;
  function automatic int two_pops();
    int q [$] = '{1, 2, 3};
    int x;
    x = q.pop_front() * 10 + q.pop_front();
    return x * 10 + q.size();
  endfunction
  function automatic int skipped(bit c);
    int q [$] = '{7, 8};
    int x;
    x = c ? q.pop_front() : 0;
    x = (c && q.pop_back() > 0) ? x + 100 : x;
    return x * 10 + q.size();
  endfunction
  function automatic int walk_with_limit();
    int m [int];
    int k, n = 0, s = 0;
    for (int i = 0; i < 6; i++) m[i * 2] = i;
    if (m.first(k) && k == 0)
      while (m.next(k) && n < 3) begin
        s = s * 10 + m[k];
        n++;
      end
    return s;
  endfunction
  function automatic int in_index();
    int q [$] = '{2, 0};
    int a [3] = '{10, 20, 30};
    return a[q.pop_front()] + a[q.pop_front()];
  endfunction
endmodule
`)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"two_pops()", 121},
		{"skipped(0)", 2},
		{"skipped(1)", 1070},
		{"walk_with_limit()", 123},
		{"in_index()", 40},
	} {
		got, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if len(ds) != 0 {
			t.Errorf("%s: diagnostics %v", tc.expr, ds)
			continue
		}
		if n, ok := got.Int64(); !ok || n != tc.want {
			t.Errorf("%s = %v, want %d", tc.expr, got, tc.want)
		}
	}
}
