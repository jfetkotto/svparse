package elab

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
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
