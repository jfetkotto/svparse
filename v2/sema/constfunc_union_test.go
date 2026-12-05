package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// Unpacked unions in constant functions (LRM 7.3): the member last written
// reads back, and an integral member written shows through the others.
const unionFuncs = `
module top;
  typedef struct { int a; int b; } pair_t;
  typedef union { int i; shortint s; byte b; } num_u;
  typedef union { pair_t p; int i; } mix_u;
  typedef struct { int tag; num_u v; } boxed_t;
  typedef union tagged { int i; void none; } opt_u;

  function automatic int same_member();
    num_u u;
    u.i = 12345;
    return u.i;
  endfunction
  function automatic int narrower();
    num_u u;
    u.i = 32'h0001_0203;
    return u.s * 1000 + u.b;
  endfunction
  function automatic int wider();
    num_u u;
    u.i = 0;
    u.b = -1;
    return u.i;
  endfunction
  function automatic int of_struct();
    mix_u u;
    u.p.a = 4;
    u.p.b = 5;
    return u.p.a * 10 + u.p.b;
  endfunction
  function automatic int in_struct();
    boxed_t x;
    x.tag = 1;
    x.v.s = 16'sd300;
    return x.tag * 100000 + x.v.i;
  endfunction
  function automatic int copy_union();
    num_u u, w;
    u.i = 7;
    w = u;
    w.i = 9;
    return u.i * 10 + w.i;
  endfunction
  function automatic int tagged_local();
    opt_u o;
    return 0;
  endfunction
endmodule
`

func TestConstantFunctionUnions(t *testing.T) {
	m, c := model(t, unionFuncs)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"same_member()", 12345},
		{"narrower()", 0x0203*1000 + 3},
		{"wider()", 255},
		{"of_struct()", 45},
		{"in_struct()", 100000 + 300},
		{"copy_union()", 79},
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
	_, ds := m.Eval(top, parseExprText(t, "tagged_local()"), nil)
	if len(ds) == 0 || ds[0].Code != diag.CodeNotConstant || !strings.Contains(ds[0].Message, "opt_u") {
		t.Errorf("tagged_local(): want a not-constant error naming opt_u, got %v", ds)
	}
}
