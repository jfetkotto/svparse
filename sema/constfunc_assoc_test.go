package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// Associative arrays in constant functions (LRM 7.8, 7.9): lookup, missing
// keys, methods, key order, patterns and foreach.
const assocFuncs = `
module top;
  typedef struct { int a; int b; } e_t;
  localparam int IDS [5] = '{30, 10, 20, 10, -5};
  localparam int LUT [string] = '{"b": 5, "a": 4};

  function automatic int count_ids();
    int seen [int];
    foreach (IDS[i]) seen[IDS[i]] += 1;
    return seen.num() * 1000 + seen[10] * 100 + seen[99] * 10 + seen.exists(20);
  endfunction
  function automatic int first_next();
    int m [int];
    int k;
    int s = 0;
    m[7] = 1; m[-3] = 2; m[40] = 3; m[0] = 4;
    if (m.first(k)) do s = s * 100 + (k + 50); while (m.next(k));
    return s;
  endfunction
  function automatic int last_prev();
    int m [byte];
    byte k;
    int s = 0;
    m[8'sd5] = 1; m[-8'sd1] = 1; m[8'sd3] = 1;
    if (m.last(k)) do s = s * 10 + (k + 2); while (m.prev(k));
    return s;
  endfunction
  function automatic int strings_order();
    int m [string];
    string k;
    int s = 0;
    m["pear"] = 3; m["apple"] = 1; m["fig"] = 2;
    foreach (m[key]) s = s * 10 + m[key];
    void'(m.first(k));
    return s * 10 + m[k];
  endfunction
  function automatic int deletes();
    int m [int] = '{1: 10, 2: 20, 3: 30};
    m.delete(2);
    m.delete(9);
    return m.num() * 100 + m[3] / 10 + m[2];
  endfunction
  function automatic int delete_all();
    int m [int] = '{1: 10};
    m.delete();
    return m.num();
  endfunction
  function automatic int of_structs();
    e_t m [string];
    m["x"].a = 4;
    m["x"].b = 5;
    m["y"] = '{a: 1, b: 2};
    return m["x"].a * 1000 + m["x"].b * 100 + m["y"].b * 10 + m.num();
  endfunction
  function automatic int copy_independent();
    int m [int] = '{1: 1};
    int n [int];
    n = m;
    n[1] = 5;
    n[2] = 6;
    return m[1] * 100 + m.num() * 10 + n.num();
  endfunction
  function automatic int wild_keys();
    int m [*];
    m[5] = 1;
    m[2] = 2;
    return m.num() * 10 + m[2];
  endfunction
  function automatic int x_key();
    int m [integer];
    m['x] = 1;
    return m.num();
  endfunction
  function automatic int bad_walk();
    int m [int];
    return m.first();
  endfunction
endmodule
`

func TestConstantFunctionAssocArrays(t *testing.T) {
	m, c := model(t, assocFuncs)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"count_ids()", 4000 + 200 + 0 + 1},
		{"first_next()", 47_50_57_90}, // keys -3, 0, 7, 40
		{"last_prev()", 751},          // keys 5, 3, -1
		{"strings_order()", 1231},     // apple, fig, pear, then k is "apple"
		{"deletes()", 203},
		{"delete_all()", 0},
		{"of_structs()", 4522},
		{"copy_independent()", 112},
		{"wild_keys()", 22},
		{`LUT["b"] * 10 + LUT["a"] + LUT.num() * 100`, 254},
		{"x_key()", 0},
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
	_, ds := m.Eval(top, parseExprText(t, "bad_walk()"), nil)
	if len(ds) == 0 || ds[0].Code != diag.CodeNotConstant || !strings.Contains(ds[0].Message, "one key variable") {
		t.Errorf("bad_walk(): got %v", ds)
	}
}
