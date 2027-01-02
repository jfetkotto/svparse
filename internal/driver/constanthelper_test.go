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

// An invalid implicit variable (LRM 13.4.1) must not hide independent
// name lookup failures in a select's index or bounds (LRM 23.9).
func TestBareMethodSelectDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		source  string
		missing int
	}{
		{`class C;
   static function int f(); return J::h[missing]; endfunction
 endclass
 module top; localparam int X=C::f(); endmodule`, 1},
		{`module top; localparam int X=J::h[unknown +: missing]; endmodule`, 2},
		{`module top; localparam int X=J::h[unknown:missing]; endmodule`, 2},
	} {
		file := write(t, t.TempDir(), "top.sv", `class J; static function int h(); return 3; endfunction endclass
`+tc.source)
		res, err := Analyze(context.Background(), Options{Files: []string{file}, Elaborate: true})
		if err != nil {
			t.Fatal(err)
		}
		var names, selects int
		for _, d := range res.Diagnostics {
			switch {
			case d.Code == diag.CodeUndeclared && d.Clause == "23.9":
				names++
			case d.Code == diag.CodeInvalidExpression && d.Clause == "13.4.1":
				selects++
			}
		}
		if names != tc.missing || selects != 1 || len(res.Diagnostics) != 1+tc.missing {
			t.Errorf("%s got %v, want one select error and %d undeclared names", tc.source, res.Diagnostics, tc.missing)
		}
	}
}
