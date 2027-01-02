package driver

import (
	"context"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// Checking the entire function (LRM 13.4.3) must not report a second
// error for an invalid call already diagnosed by name (LRM 13.5).
func TestInvalidClassHelperReportedOnce(t *testing.T) {
	for _, tc := range []struct{ member, code string }{
		{"", diag.CodeUndeclared},
		{"static int p;", diag.CodeInvalidExpression},
	} {
		file := write(t, t.TempDir(), "top.sv", `class J; `+tc.member+` endclass
class C;
  static function int f();
    if (0) return J::p(1);
    return 3;
  endfunction
endclass
module top; localparam int Y=C::f(); endmodule`)
		res, err := Analyze(context.Background(), Options{Files: []string{file}, Elaborate: true})
		if err != nil {
			t.Fatal(err)
		}
		ds := res.Diagnostics
		if len(ds) != 1 || ds[0].Code != tc.code || ds[0].Clause != "13.5" {
			t.Errorf("expected one %s error, got %v", tc.code, ds)
		}
	}
}
