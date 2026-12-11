package elab

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// A vector is a packed array of bits and takes an assignment pattern as one,
// the first item the most significant (LRM 7.4.1, 10.9.1).
func TestVectorAssignmentPattern(t *testing.T) {
	const src = `
module top;
  localparam bit A = 1'b1;
  localparam bit B = 1'b0;
  function automatic bit [2:0] mask(input bit [2:0] m); return m; endfunction
  function automatic bit [2:0] built();
    bit [2:0] v;
    v = '{1'b1, 1'b1, 1'b0};
    return v;
  endfunction
  localparam bit [1:0] PAIR = '{A, B};
  localparam bit [2:0] ARG = mask('{A, B, 1'b1});
  localparam bit [2:0] BODY = built();
  localparam bit [3:0] DEF = '{default: 1'b1};
  localparam bit [3:0] REP = '{2{1'b1, 1'b0}};
  localparam logic [1:0] X = '{1'bx, 1'b1};
  localparam bit [1:0][2:0][0:0] NEST = '{'{'{1'b1}, '{1'b0}, '{1'b1}}, '{'{1'b0}, '{1'b1}, '{1'b1}}};
endmodule`
	n := mustElab(t, src, Options{}).Tops[0]
	for name, want := range map[string]string{
		"PAIR": "2'b10", "ARG": "3'b101", "BODY": "3'b110", "DEF": "4'hf", "REP": "4'ha",
		"X": "2'bx1", "NEST": "6'b101011",
	} {
		if got := paramStr(n, name); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
	for name, c := range map[string]struct{ decl, msg string }{
		"too many": {"bit [1:0] v = '{1'b1, 1'b0, 1'b1}", "3 items"},
		"too few":  {"bit [2:0] v = '{1'b1, 1'b0}", "no value for element 2"},
		"an int":   {"int v = '{1'b1}", "no value for element 1"}, // 32 bits (LRM 6.11.1)
		"a bit":    {"bit v = '{1'b1}", "needs an array or struct"},
	} {
		_, ds := elaborate(t, "module top; localparam "+c.decl+"; endmodule", Options{})
		if len(ds) == 0 || ds[0].Severity != diag.Error || !strings.Contains(ds[0].Message, c.msg) {
			t.Errorf("%s: %v, want an error saying %q", name, ds, c.msg)
		}
	}
}

// A branch a constant if condition does not take is never evaluated, so a
// part-select that runs the other way in it is not reported; the taken branch
// still is. A parameter given by the instance decides the branch.
func TestUntakenBranchIsNotEvaluated(t *testing.T) {
	const body = `
  logic [31:0] x; logic [3:0] y;
  always_comb begin
    if (SEL == 1) y = 0;
    else y = x[A-1:B];
  end
  always_comb begin
    if (SEL == 0) y = 0;
    else y = x[A-1:B];
  end`
	for name, c := range map[string]struct {
		sel  string
		want int
	}{
		"first untaken": {"1", 1}, // only the second block's else is taken
		"both taken":    {"0", 1}, // the first block's else is untaken, the second's then
	} {
		src := "module top #(parameter SEL = " + c.sel + ", A = 2, B = 2); " + body + "\nendmodule"
		_, ds := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
		n := 0
		for _, d := range ds {
			if strings.Contains(d.Message, "runs the other way") {
				n++
			}
		}
		if n != c.want {
			t.Errorf("%s: %d part-select errors, want %d: %v", name, n, c.want, ds)
		}
	}
}
