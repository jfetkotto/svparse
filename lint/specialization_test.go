package lint

import (
	"strings"
	"testing"
)

// Two instances of leaf have the same key, but the upward name cfg.d reaches
// a 4-bit signal under w4 and an 8-bit one under w8 (LRM 23.8): an instance that
// read a hierarchical name is analysed again in each place, so the truncation
// under w8 is found although w4's leaf came first.
func TestSpecializationsAnalyseHierarchicalNamesAgain(t *testing.T) {
	got := findings(t, "width-truncation", `module leaf (output logic [3:0] o);
  assign o = cfg.d;
endmodule
module cfg_m #(parameter int N = 1) ();
  logic [N-1:0] d;
endmodule
module wrap #(parameter int N = 1) (output logic [3:0] o);
  cfg_m #(N) cfg ();
  leaf l (o);
endmodule
module top (output logic [3:0] o1, o2);
  wrap #(4) w4 (o1);
  wrap #(8) w8 (o2);
endmodule
`)
	want := []string{"8-bit value assigned to a 4-bit target: the upper 4 bit(s) are lost"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got %q, want %q", got, want)
	}
}
