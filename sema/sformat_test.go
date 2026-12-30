package sema

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/svint"
)

// TestSformatfIsConstant evaluates $sformatf in parameters; each expected
// string is what slang 12.2 makes of the same declaration.
func TestSformatfIsConstant(t *testing.T) {
	m, c := model(t, `module top;
  localparam int I = 7;
  localparam string A = $sformatf("m_%0d", I);
  localparam string B = $sformatf("[%d|%4d|%-4d|%h|%0h|%b|%o]", 8'd5, 3, 3, 8'hA, 8'hA, 4'b101, 6'o17);
  localparam string C = $sformatf("%s=%0d%%", "x", -2);
  localparam string D = $sformatf("%f %.2f %e %c", 1.5, 3.14159, 100.0, 8'h41);
  localparam string E = $sformatf("%c%c%c%c%c%C", 8'h41, 8'h7f, 8'h80, 8'hc3, 8'hff, 16'h1281);
  localparam string G = $sformatf("%d|%h|%0b|%x", -8'sd3, 12'hz0f, 4'b0, 32'd255);
  localparam string T = $sformatf("[%t|%0t]", 5, 6);
  localparam string P = $psprintf("%0d", 3);
  localparam string FEW = $sformatf("%0d %0d", 1);
  localparam string MANY = $sformatf("%0d", 1, 2);
  localparam string HIER = $sformatf("%m");
endmodule`)
	top := defScope(t, m, c, "top")
	for name, want := range map[string]string{
		"A": "m_7",
		"B": "[  5|   3|3   |0a|a|0101|17]",
		"C": "x=-2%",
		"D": "1.500000 3.14 1.000000e+02 A",
		"E": "A\x7f\x80\xc3\xff\x81",
		"G": "  -3|z0f|0|000000ff",
		"T": "[                   5|6]",
		"P": "3",
	} {
		sym, _ := top.Own(name)
		v, ds := m.ParamValue(sym, &Env{})
		if len(ds) != 0 || v.Kind != ConstString || v.Str != want {
			t.Errorf("%s = %q %v, want %q", name, v.Str, ds, want)
		}
	}
	for _, name := range []string{"FEW", "MANY", "HIER"} {
		sym, _ := top.Own(name)
		if _, ds := m.ParamValue(sym, &Env{}); len(ds) != 1 || ds[0].Code != diag.CodeNotConstant {
			t.Errorf("%s: %v", name, ds)
		}
	}
}

// FuzzFormatConstNeverPanics feeds formatConst any format string, with an
// integer, a real and a string argument.
func FuzzFormatConstNeverPanics(f *testing.F) {
	for _, s := range []string{"%0d", "%-4.2f|%h", "%", "%5", "%.", "%1025d", "%s%c%t%%"} {
		f.Add(s)
	}
	args := []Const{intConst(svint.FromInt64(8, -3).AsSigned()), realConst(2.5), strConst("ab")}
	f.Fuzz(func(t *testing.T, format string) {
		for n := 0; n <= len(args); n++ {
			formatConst(format, args[:n], maxConstText)
		}
	})
}
