package elab

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// The assignment check runs over the distinct specializations on a pool of
// goroutines, each with copies of the environments it reaches; what it finds
// is the same as checking them one at a time. The design has many
// specializations reading one interface instance, hierarchical names (whose
// nodes are checked again for each instance of their key) and parameterized
// classes, so the race detector sees the shared parts.
func TestParallelAssignmentCheckMatchesSerial(t *testing.T) {
	var b strings.Builder
	b.WriteString(`interface bus #(parameter int W = 8); logic [W-1:0] d; endinterface
class box #(parameter int N = 1); typedef logic [N-1:0] arr_t [2]; arr_t v; function void set(); logic [3:0] w [2]; v = w; endfunction endclass
`)
	for i := 1; i <= 24; i++ {
		fmt.Fprintf(&b, `module m%d #(parameter int P = %d) (bus b);
  logic [P-1:0] x;
  logic [3:0] y;
  int k;
  logic [P-1:0] arr [2];
  logic [3:0] fixed [2];
  box #(P) bx;
  initial begin x = b.d; y = top.shared; k = bx; arr = fixed; end
  assign y = x[P-1 -: 2];
endmodule
`, i, i)
	}
	b.WriteString("module top;\n  logic [3:0] shared;\n  bus #(16) b();\n")
	for i := 1; i <= 24; i++ {
		fmt.Fprintf(&b, "  m%d #(%d) a%d(b);\n  m%d #(%d) c%d(b);\n  m%d #(%d) e%d(b);\n", i, i+2, i, i, i+2, i, i, i+5, i)
	}
	b.WriteString("endmodule\n")
	src := b.String()

	defer func(w int) { checkWorkers = w }(checkWorkers)
	checkWorkers = 1
	_, want := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true})
	if len(want) < 24 {
		t.Fatalf("the design should give findings in every module, got %d", len(want))
	}
	checkWorkers = 8
	for i := 0; i < 5; i++ {
		if _, got := elaborate(t, src, Options{Tops: []string{"top"}, CheckAssignments: true}); !reflect.DeepEqual(got, want) {
			t.Fatalf("run %d: %d findings in parallel, %d in turn\n%v\n%v", i, len(got), len(want), got, want)
		}
	}
}

// Interfaces that elaboration never made have their environments worked out
// by the look-ahead (ifaceenv.go): an interface array whose size is not
// constant, an interface inside one, and the interface port of an instance
// that instantiates itself. The workers ask for them at once, so they are
// worked out before the check (freeze); run with -race.
func TestParallelCheckLooksAheadOnce(t *testing.T) {
	var b strings.Builder
	b.WriteString("interface bus #(parameter int W = 8); logic [7:0] d [W]; endinterface\n")
	b.WriteString("interface outer #(parameter int W = 8); bus #(W) in (); endinterface\n")
	b.WriteString("module rc (bus p); logic [7:0] v [3]; assign v = p.d; rc r (.p(p)); endmodule\n")
	for i := 1; i <= 24; i++ {
		fmt.Fprintf(&b, "module m%d; logic q; bus #(%d) b[q](); outer #(%d) o[q](); logic [7:0] x [%d], y [%d]; assign x = b.d; assign y = o.in.d; endmodule\n", i, i+3, i+4, i, i)
	}
	b.WriteString("module top;\n  bus #(5) s ();\n  rc u (.p(s));\n")
	for i := 1; i <= 24; i++ {
		fmt.Fprintf(&b, "  m%d a%d();\n", i, i)
	}
	b.WriteString("endmodule\n")
	src := b.String()

	defer func(w int) { checkWorkers = w }(checkWorkers)
	checkWorkers = 1
	_, want := elaborateLenient("t.sv", src, Options{Tops: []string{"top"}, CheckAssignments: true})
	typed := 0
	for _, d := range want {
		if d.Code == diag.CodeIncompatibleTypes {
			typed++
		}
	}
	if typed < 24+1 {
		t.Fatalf("the reads through the interfaces not made should be typed, got %v", want)
	}
	checkWorkers = 8
	for i := 0; i < 5; i++ {
		if _, got := elaborateLenient("t.sv", src, Options{Tops: []string{"top"}, CheckAssignments: true}); !reflect.DeepEqual(got, want) {
			t.Fatalf("run %d: %d findings in parallel, %d in turn\n%v\n%v", i, len(got), len(want), got, want)
		}
	}
}
