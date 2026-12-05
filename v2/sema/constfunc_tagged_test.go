package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// Tagged unions and pattern matching in constant functions (LRM 7.3.2, 12.6).
const taggedFuncs = `
module top;
  typedef union tagged { void Invalid; int Valid; } opt_t;
  typedef struct { int lo; int hi; } span_t;
  typedef union tagged { span_t Span; opt_t Opt; } shape_t;
  typedef struct { opt_t o; int w; } rec_t;

  function automatic opt_t make(int v);
    if (v < 0) return tagged Invalid;
    return tagged Valid (v * 2);
  endfunction
  function automatic int get(opt_t o);
    if (o matches tagged Valid .n) return n;
    else return -1;
  endfunction
  function automatic int classify(shape_t s);
    case (s) matches
      tagged Span '{lo: .a, hi: .b} &&& a < b: return b - a;
      tagged Span .*:                          return 0;
      tagged Opt (tagged Valid 7):              return 700;
      tagged Opt (tagged Valid .v):             return v;
      default:                                  return -9;
    endcase
  endfunction
  function automatic int direct();
    opt_t o = tagged Valid (5);
    o.Valid = o.Valid + 1;
    return o.Valid;
  endfunction
  function automatic int nested();
    rec_t r;
    r.o = tagged Valid (3);
    r.w = 4;
    if (r matches '{o: tagged Valid .x, w: .y}) return x * 10 + y;
    return 0;
  endfunction
  function automatic int wrong_read();
    opt_t o = tagged Invalid;
    return o.Valid;
  endfunction
  function automatic int wrong_write();
    opt_t o = tagged Invalid;
    o.Valid = 1;
    return 0;
  endfunction
  localparam int G1 = get(make(4));
  localparam int G2 = get(make(-1));
endmodule
`

func TestConstantFunctionTaggedUnions(t *testing.T) {
	m, c := model(t, taggedFuncs)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"G1", 8},
		{"G2", -1},
		{"classify(tagged Span ('{lo: 2, hi: 9}))", 7},
		{"classify(tagged Span ('{lo: 9, hi: 2}))", 0},
		{"classify(tagged Opt (tagged Valid (7)))", 700},
		{"classify(tagged Opt (tagged Valid (6)))", 6},
		{"classify(tagged Opt (tagged Invalid))", -9},
		{"direct()", 6},
		{"nested()", 34},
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
		{"wrong_read()", "holds member Invalid, not Valid"},
		{"wrong_write()", "only be set by a tagged expression"},
	} {
		_, ds := m.Eval(top, parseExprText(t, tc.expr), nil)
		if len(ds) == 0 || ds[0].Code != diag.CodeNotConstant || !strings.Contains(ds[0].Message, tc.msg) {
			t.Errorf("%s: want %q, got %v", tc.expr, tc.msg, ds)
		}
	}
	// The pattern variables are declared, so nothing is reported undeclared.
	for _, d := range m.CheckNames() {
		t.Errorf("CheckNames: %v", d)
	}
}
