package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// The array methods of LRM 7.12 with and without with clauses, in constant
// functions and in plain constant expressions.
const methodFuncs = `
module top;
  typedef struct { int k; int v; } kv_t;
  localparam int P [5] = '{5, 3, 8, 3, 1};
  localparam int PSUM = P.sum() with (item > 2 ? item : 0);
  localparam kv_t KV [4] = '{'{k:2, v:1}, '{k:1, v:2}, '{k:2, v:3}, '{k:1, v:4}};

  function automatic int digits(int q [$]);
    int s = 0;
    foreach (q[i]) s = s * 10 + q[i];
    return s;
  endfunction
  function automatic int finds();
    int q [$] = '{5, 3, 8, 3, 1};
    return digits(q.find with (item > 2)) * 10 + digits(q.find_first with (item < 4));
  endfunction
  function automatic int find_indices();
    int q [$] = '{5, 3, 8, 3, 1};
    return digits(q.find_index(x) with (x == 3)) * 100 + digits(q.find_last_index with (item == 3));
  endfunction
  function automatic int extremes();
    int a [4] = '{4, -2, 9, 0};
    int mn [$], mx [$];
    mn = a.min();
    mx = a.max() with (-item);
    return mn[0] * 100 + mx[0];
  endfunction
  function automatic int uniques();
    int q [$] = '{1, 2, 1, 3, 2};
    return digits(q.unique()) * 1000 + digits(q.unique_index());
  endfunction
  function automatic int uses_index();
    int q [$] = '{10, 20, 30, 40};
    return q.sum() with (item.index > 1 ? item : 0);
  endfunction
  function automatic int sorts();
    int q [$] = '{3, 1, 2};
    int r [$];
    q.sort();
    r = q;
    r.rsort();
    q.reverse();
    return digits(q) * 1000 + digits(r);
  endfunction
  function automatic int stable_key();
    kv_t a [4] = KV;
    a.sort with (item.k);
    return a[0].v * 1000 + a[1].v * 100 + a[2].v * 10 + a[3].v;
  endfunction
  function automatic int assoc_find();
    int m [string];
    string ks [$];
    m["b"] = 2; m["a"] = 9; m["c"] = 5;
    ks = m.find_index with (item > 4);
    return ks.size() * 100 + m.max()[0] + m.sum();
  endfunction
  function automatic int shuffled();
    int q [$] = '{1, 2};
    q.shuffle();
    return q[0];
  endfunction
  function automatic int find_without_with();
    int q [$] = '{1};
    int r [$];
    r = q.find();
    return 0;
  endfunction
endmodule
`

func TestArrayMethods(t *testing.T) {
	m, c := model(t, methodFuncs)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"finds()", 5383*10 + 3},
		{"find_indices()", 13*100 + 3},
		{"extremes()", -200 - 2},
		{"uniques()", 123*1000 + 13},
		{"uses_index()", 70},
		{"sorts()", 321*1000 + 321},
		{"stable_key()", 2413},
		{"assoc_find()", 200 + 9 + 16},
		{"PSUM", 19},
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
	for _, tc := range []struct{ expr, msg string }{
		{"shuffled()", "random"},
		{"find_without_with()", "needs a with clause"},
	} {
		_, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		found := false
		for _, d := range ds {
			found = found || d.Code == diag.CodeNotConstant && strings.Contains(d.Message, tc.msg)
		}
		if !found {
			t.Errorf("%s: want %q, got %v", tc.expr, tc.msg, ds)
		}
	}
}
