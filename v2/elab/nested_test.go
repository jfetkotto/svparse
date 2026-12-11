package elab

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// A module declared inside another is instantiated by the enclosing module, and
// is visible nowhere else (LRM 23.4).
func TestNestedModuleInstances(t *testing.T) {
	d := mustElab(t, `module outer #(parameter int W = 2);
  logic x;
  module inner #(parameter int N = 1) (input logic a);
    logic y;
    always_comb y = a & x;
    module deep; endmodule
    deep dd ();
  endmodule
  inner #(.N(W)) i1 (.a(x));
  inner i2 (x);
endmodule`, Options{})
	got := tree(d)
	for _, want := range []string{"outer : outer", "i1 : inner", "dd : deep", "i2 : inner"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if n := d.Find("outer.i1"); n == nil || paramStr(n, "N") != "32'sh00000002" {
		t.Errorf("i1.N = %v", n)
	}
	if len(d.Tops) != 1 {
		t.Errorf("a nested module is not a top: %s", got)
	}
}

func TestNestedModuleHidesATopLevelOne(t *testing.T) {
	d := mustElab(t, `module m; endmodule
module outer;
  module m #(parameter int P = 7); endmodule
  m u ();
endmodule`, Options{Tops: []string{"outer"}})
	if n := d.Find("outer.u"); n == nil || paramStr(n, "P") != "32'sh00000007" {
		t.Errorf("the nested m must win inside outer: %v", n)
	}
}

func TestNestedModuleIsNotVisibleOutside(t *testing.T) {
	_, ds := elaborate(t, `module outer; module inner; endmodule endmodule
module other; inner u (); endmodule`, Options{})
	found := false
	for _, x := range ds {
		found = found || x.Code == diag.CodeUnknownModule
	}
	if !found {
		t.Errorf("want unknown-module, got %v", ds)
	}
}

// "binsof(cp.bin)" in a cross names a coverpoint of the covergroup, not an
// instance above (LRM 19.6.1.2), whatever order the passes run in.
func TestCoverpointBinIsNotAnUpwardReference(t *testing.T) {
	for i := 0; i < 20; i++ {
		mustElab(t, `module m(input logic clk, input logic [3:0] a);
  covergroup cg @(posedge clk);
    cp: coverpoint a { bins x = {1}; }
    cx: cross cp, cp { bins s = binsof(cp.x); }
  endgroup
endmodule`, Options{})
	}
}
