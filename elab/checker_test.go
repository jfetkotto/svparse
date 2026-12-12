package elab

import "testing"

// A checker instance is not a missing module, and specify blocks name real
// signals.
func TestCheckersAndSpecifyElaborate(t *testing.T) {
	src := `checker chk (input logic a, event clk);
  rand bit r;
  assert property (@clk a |-> r);
endchecker
module m (input a, clk, d, output q);
  reg ntf;
  chk c0 (a, posedge clk);
  assign q = d;
  specify
    specparam t = 2;
    (a => q) = t;
    $setuphold(posedge clk, d, t, t, ntf, , , dclk, dd);
  endspecify
  localparam int u = t;
endmodule`
	if _, ds := elaborate(t, src, Options{Tops: []string{"m"}}); len(ds) != 0 {
		t.Errorf("diagnostics: %v", ds)
	}
}
