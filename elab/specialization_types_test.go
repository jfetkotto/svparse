package elab

import (
	"strings"
	"testing"
)

// Instances that differ only in a type parameter are analysed apart: what is
// wrong with one is not seen by looking at the other.
func TestSpecialisationIncludesTypeParameters(t *testing.T) {
	_, ds := elaborate(t, `
module sub #(parameter type T = logic) ();
  localparam int N = $bits(T);
  logic [3:0] r;
  assign r[0 +: N - 1] = 0;
endmodule
module top;
  sub #(.T(logic [3:0])) a ();
  sub #(.T(logic))       b ();
endmodule`, Options{Tops: []string{"top"}})
	if len(ds) != 1 || !strings.Contains(ds[0].Message, "must be positive, it is 0 here") {
		t.Errorf("%v", ds)
	}
}

// The key follows what a type is, not what it is called.
func TestSpecialisationKeyOfTypes(t *testing.T) {
	d := mustElab(t, `
package p;
  typedef enum {A, B} one_t;
  typedef enum {C, D} two_t;
  typedef struct packed { logic [3:0] x; } s4_t;
  typedef struct packed { logic [4:0] x; } s5_t;
endpackage
module sub #(parameter type T = logic) (); endmodule
module wrap #(parameter int W = 1) ();
  typedef logic [W-1:0] id_t;
  sub #(.T(id_t)) u ();
endmodule
module top;
  import p::*;
  sub #(.T(one_t)) e1 ();
  sub #(.T(two_t)) e2 ();
  sub #(.T(one_t)) e3 ();
  sub #(.T(s4_t)) s4 ();
  sub #(.T(s5_t)) s5 ();
  sub #(.T(logic [3:0])) v4 ();
  sub #(.T(logic [0:3])) r4 ();
  sub #(.T(logic signed [3:0])) g4 ();
  sub #(.T(bit [3:0])) b4 ();
  wrap #(4) w4 ();
  wrap #(5) w5 ();
endmodule`, Options{Tops: []string{"top"}})
	keys := map[string]string{}
	for _, p := range []string{"e1", "e2", "s4", "s5", "v4", "r4", "g4", "b4", "w5.u"} {
		k := d.Find("top." + p).SpecializationKey()
		if other, ok := keys[k]; ok {
			t.Errorf("%s and %s share a key", other, p)
		}
		keys[k] = p
	}
	for _, same := range [][2]string{{"e1", "e3"}, {"v4", "w4.u"}} {
		if d.Find("top."+same[0]).SpecializationKey() != d.Find("top."+same[1]).SpecializationKey() {
			t.Errorf("%s and %s have the same type and different keys", same[0], same[1])
		}
	}
}
