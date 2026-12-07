package elab

import (
	"strings"
	"testing"
)

func TestAssignmentTypesChecked(t *testing.T) {
	_, ds := elaborate(t, `module top;
  typedef enum logic [1:0] {A, B} e_t;
  class C; endclass
  e_t e; int n; int a [4]; int b [3]; string s; C h;
  assign a = b;
  initial begin
    e = n;
    n = a;
    h = n;
    s <= a;
  end
  function automatic void f(); e_t l; int k; l = k; endfunction
endmodule
`, Options{CheckAssignments: true})
	var got []string
	for _, d := range ds {
		got = append(got, d.Code)
	}
	want := "incompatible-types cast-required incompatible-types incompatible-types incompatible-types cast-required"
	if strings.Join(got, " ") != want {
		t.Errorf("codes = %v\n%v", got, ds)
	}
}

// Sizes are the instance's, and only the generate branches it elaborates are
// checked.
func TestAssignmentCheckUsesInstanceValues(t *testing.T) {
	mustElab(t, `module child #(parameter int N = 1, parameter int W = 16) ();
  int a [N]; int b [3];
  logic [W-1:0] x [2]; logic [7:0] y [2];
  if (N == 3) begin : g assign a = b; end
  if (W == 8) begin : h assign x = y; end
endmodule
module top; child #(.N(3), .W(8)) u (); child v (); endmodule
`, Options{CheckAssignments: true})
}

// A class handle assigns to an interface class it implements (LRM 8.26.5).
func TestAssignToImplementedInterfaceClass(t *testing.T) {
	mustElab(t, `module top;
  interface class I; pure virtual function void f(); endclass
  interface class J extends I; endclass
  class B implements J; virtual function void f(); endfunction endclass
  class D extends B; endclass
  I i; J j; D d;
  initial begin i = d; j = d; i = j; end
endmodule
`, Options{CheckAssignments: true})
}

// The check is only made when asked for.
func TestAssignmentCheckIsOptional(t *testing.T) {
	mustElab(t, "module top; int a [4]; int b [3]; assign a = b; endmodule", Options{})
}
