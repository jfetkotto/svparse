package lint

import (
	"strings"
	"testing"
)

// TestUnusedTypedefEnumMembers: an enum typedef counts as used when one of
// its members is, as slang counts it; one whose members are all unused, and
// any other typedef nothing names, is reported.
func TestUnusedTypedefEnumMembers(t *testing.T) {
	src := `module top (input logic clk, input logic [1:0] in, output logic o);
  typedef enum logic [1:0] {IDLE, RUN, DONE} state_t;
  logic [1:0] st;
  always_ff @(posedge clk) if (st == IDLE) st <= RUN; else st <= in;
  typedef enum logic {OFF, ON} spare_t;
  typedef logic [3:0] nib_t;
  typedef logic [3:0] word_t;
  word_t w;
  assign w = in;
  assign o = st[0] ^ w[0];
endmodule`
	got := strings.Join(findings(t, "unused-typedef", src), " | ")
	if want := `typedef "nib_t" is never used | typedef "spare_t" is never used`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
