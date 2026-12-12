package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// The string (LRM 6.16) and enum (LRM 6.19.5) methods as constant built-in
// method calls (LRM 11.2.1) and inside constant functions (LRM 13.4.3).
const valueMethods = `
module top;
  typedef enum logic [1:0] { A = 1, B = 2, C = 3 } e_t;
  localparam string P = "Hello_42";
  localparam e_t E = B;
  e_t v;
  function automatic string setters();
    string s = "abc", t;
    s.putc(1, "X");
    s.putc(9, "Y");
    s.putc(0, 0);
    t.itoa(-42); s = {s, t};
    t.hextoa(255); s = {s, ",", t};
    t.octtoa(8); s = {s, ",", t};
    t.bintoa(5); s = {s, ",", t};
    t.realtoa(2.5); s = {s, ",", t};
    return s;
  endfunction
  function automatic int locals();
    string s = "x12";
    return s.substr(1, 2).atoi() + s.getc(0) + s.getc(7);
  endfunction
  function automatic e_t wrap(); e_t x = C; return x.next(); endfunction
  function automatic e_t outside(); e_t x; return x.prev(); endfunction
endmodule
`

func TestValueMethods(t *testing.T) {
	m, c := model(t, valueMethods)
	top := defScope(t, m, c, "top")
	for _, tc := range []struct {
		expr string
		want int64
	}{
		{"P.len()", 8},
		{"P.substr(6, 7).atoi()", 42},
		{"P.substr(5, 9).len()", 0},
		{"P.compare(\"Help\") < 0", 1},
		{"P.icompare(\"HELLO_42\")", 0},
		{"P.getc(1)", 'e'},
		{"P.getc(-1)", 0},
		{"P.toupper() == \"HELLO_42\"", 1},
		{"P.tolower() == \"hello_42\"", 1},
		{"string'(\"1_0fz\").atohex()", 0x10f},
		{"string'(\"129\").atooct()", 0o12},
		{"string'(\"1012\").atobin()", 5},
		{"string'(\"3.5e1x\").atoreal() == 35.0", 1},
		{"locals()", 12 + 'x'},
		{"E.name() == \"B\"", 1},
		{"E.next(2)", 1},
		{"E.prev()", 1},
		{"E.next(4)", 3},
		{"v.num()", 3},
		{"v.first()", 1},
		{"v.last()", 3},
		{"wrap()", 1},
		{"setters() == \"aXc-42,ff,10,101,2.5\"", 1},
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
	// Not a member: next and prev give the type's default (LRM 6.19.5.3).
	if got, ds := m.Eval(top, parseExprText(t, "outside()"), nil); len(ds) != 0 || got.Int.IsKnown() {
		t.Errorf("outside() = %v %v, want x", got, ds)
	}
	// A string setter changes its receiver, so it is no constant expression.
	_, ds := m.Eval(top, parseExprText(t, "P.itoa(3)"), nil)
	found := false
	for _, d := range ds {
		found = found || d.Code == diag.CodeNotConstant && strings.Contains(d.Message, "changes the string")
	}
	if !found {
		t.Errorf("P.itoa(3): want a not-constant error, got %v", ds)
	}
}
