package sema

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// A chandle holds only null at compile time (LRM 6.14).
func TestConstantFunctionChandles(t *testing.T) {
	m, c := model(t, `
module top;
  function automatic chandle pass(chandle h);
    return h;
  endfunction
  function automatic int handles();
    chandle a, b;
    a = null;
    b = pass(a);
    return (a == null) * 1000 + (a == b) * 100 + (a != null) * 10 + (b ? 5 : 1);
  endfunction
  function automatic int add_to_handle();
    chandle a;
    return a + 1;
  endfunction
endmodule
`)
	top := defScope(t, m, c, "top")
	got, ds := m.Eval(top, parseExprText(t, "handles()"), nil)
	if n, ok := got.Int64(); len(ds) != 0 || !ok || n != 1101 {
		t.Errorf("handles() = %v %v, want 1101", got, ds)
	}
	_, ds = m.Eval(top, parseExprText(t, "add_to_handle()"), nil)
	if len(ds) == 0 || (ds[0].Code != diag.CodeNotConstant && ds[0].Code != diag.CodeIncompatibleTypes) || !strings.Contains(ds[0].Message, "chandle") {
		t.Errorf("add_to_handle(): got %v", ds)
	}
}
