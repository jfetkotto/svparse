package elab

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// TestAggregateTypesAcrossInstances connects ports of struct, union and enum
// types declared once (in $unit and in a package) between instances. Each
// instance resolves the types afresh, and the copies are still one type (LRM
// 6.22.1), as fx68k's s_clks and ariane's fu_data_t are.
func TestAggregateTypesAcrossInstances(t *testing.T) {
	src := `
typedef struct { logic a; logic [3:0] b; } s_t;
package p;
  typedef union { int i; shortreal r; } u_t;
  typedef enum { A, B } e_t;
endpackage
module leaf (input s_t s, input p::u_t u, input p::e_t e, output s_t so);
  assign so = s;
endmodule
module top;
  s_t s, so; p::u_t u; p::e_t e;
  leaf u0 (.s(s), .u(u), .e(e), .so(so));
  leaf u1 (.s(so), .u(u), .e(e), .so());
endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	for _, d := range ds {
		if d.Code == diag.CodeIncompatibleTypes {
			t.Errorf("unexpected: %s", d)
		}
	}
}

// TestAggregateTypesStillDistinct keeps two struct declarations with the same
// members distinct types.
func TestAggregateTypesStillDistinct(t *testing.T) {
	src := `
typedef struct { logic a; } s1_t;
typedef struct { logic a; } s2_t;
module leaf (input s1_t s); endmodule
module top; s2_t v; leaf u (.s(v)); endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	n := 0
	for _, d := range ds {
		if d.Code == diag.CodeIncompatibleTypes {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("want one incompatible-types error, got %v", ds)
	}
}
