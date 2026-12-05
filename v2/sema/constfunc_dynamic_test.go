package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// Dynamic arrays and queues in constant functions (LRM 7.5, 7.10), their
// methods (LRM 7.5.3, 7.10.2, 7.12.3) and foreach (LRM 12.7.3).
const dynFuncs = `
module top;
  typedef struct { int w; int q [$]; } rec_t;
  localparam int W [4] = '{8, 16, 4, 2};
  localparam int D [3:0] = '{3, 2, 1, 0};

  function automatic int push_fill();
    int q [$];
    for (int i = 0; i < 5; i++) q.push_back(i * 10);
    q.push_front(-1);
    return q.size() * 1000 + q[0] + q[$] + q[1];
  endfunction
  function automatic int new_fill();
    int d [];
    d = new[4];
    for (int i = 0; i < d.size(); i++) d[i] = i + 1;
    d = new[6](d);
    return d.sum() + d.size() * 100 + d[5];
  endfunction
  function automatic int drain();
    int q [$] = '{1, 2, 3, 4};
    int total = 0;
    int x;
    while (q.size() > 0) begin
      x = q.pop_front();
      total = total * 10 + x;
    end
    return total;
  endfunction
  function automatic int pop_in_expr();
    int q [$] = '{1};
    return 10 + q.pop_front();
  endfunction
  function automatic int pop_back_sum();
    int q [$] = '{1, 2, 3};
    int x;
    x = q.pop_back();
    q.pop_back();
    return x * 10 + q.size();
  endfunction
  function automatic int edit();
    int q [$] = '{1, 2, 3};
    q.insert(1, 9);
    q.delete(0);
    q.insert(10, 7);
    return q[0] * 100 + q[1] * 10 + q[2] + q.size() * 1000;
  endfunction
  function automatic int append_by_index();
    int q [$];
    q[0] = 5;
    q[q.size()] = 6;
    q[$+1] = 7;
    q[9] = 1;
    return q.size() * 100 + q[$] * 10 + q[$-1];
  endfunction
  function automatic int bounded();
    int q [$:2];
    for (int i = 0; i < 6; i++) q.push_back(i);
    return q.size() * 10 + q[$];
  endfunction
  function automatic int widths();
    return W.sum() + W.product() * 0 + W.or();
  endfunction
  function automatic int foreach_fixed();
    int s = 0;
    foreach (D[i]) s = s * 10 + D[i];
    return s;
  endfunction
  function automatic int foreach_2d();
    int g [2][3];
    int s = 0;
    foreach (g[i, j]) g[i][j] = i * 3 + j;
    foreach (g[i, j]) s = s * 10 + g[i][j];
    return s;
  endfunction
  function automatic int foreach_dyn();
    int q [$] = '{4, 5, 6};
    int s = 0;
    foreach (q[k]) begin
      if (k == 2) break;
      s += q[k];
    end
    return s;
  endfunction
  function automatic int size_of_value();
    int d [];
    d = new[7];
    return $size(d) * 10 + $high(d);
  endfunction
  function automatic int struct_queue();
    rec_t r;
    r.w = 3;
    r.q.push_back(4);
    r.q.push_back(5);
    r.q[0] = 9;
    return r.w * 100 + r.q[0] * 10 + r.q.size();
  endfunction
  function automatic int empty_reads();
    int d [];
    int q [$];
    return d.size() + q.size() + $size(q);
  endfunction
  typedef int arr3_t [3];
  function automatic arr3_t to_fixed();
    int q [$] = '{7, 8, 9};
    arr3_t a;
    a = q;
    return a;
  endfunction
  localparam arr3_t TF = to_fixed();
  function automatic int fixed_to_dyn();
    int d [];
    d = W;
    d[0] = 1;
    return d.size() * 100 + d[0] * 10 + W[0];
  endfunction
  function automatic int wrong_size();
    int q [$] = '{1, 2};
    arr3_t a;
    a = q;
    return a[0];
  endfunction
  function automatic int sorted();
    int q [$] = '{3, 1};
    q.sort();
    return q[0];
  endfunction
  function automatic int with_clause();
    int q [$] = '{3, 1};
    return q.sum() with (item * 2);
  endfunction
endmodule
`

func TestConstantFunctionDynamicArrays(t *testing.T) {
	m, c := model(t, dynFuncs)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"push_fill()", 6000 + -1 + 40 + 0},
		{"new_fill()", 10 + 600 + 0},
		{"drain()", 1234},
		{"pop_back_sum()", 31},
		{"edit()", 3000 + 900 + 20 + 3},
		{"append_by_index()", 300 + 70 + 6},
		{"bounded()", 32},
		{"widths()", 30 + 30},
		{"foreach_fixed()", 3210},
		{"foreach_2d()", 12345},
		{"foreach_dyn()", 9},
		{"size_of_value()", 76},
		{"struct_queue()", 392},
		{"empty_reads()", 0},
		{"TF[0] * 100 + TF[1] * 10 + TF[2]", 789},
		{"fixed_to_dyn()", 400 + 10 + 8},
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
		{"sorted()", "sort"},
		{"with_clause()", "with"},
		{"pop_in_expr()", "whole right side"},
		{"wrong_size()", "cannot assign 2 elements"},
	} {
		_, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if len(ds) == 0 || ds[0].Code != diag.CodeNotConstant || !strings.Contains(ds[0].Message, tc.msg) {
			t.Errorf("%s: want a not-constant error naming %q, got %v", tc.expr, tc.msg, ds)
		}
	}
}
