package elab

import "testing"

func TestGenerateBlockImplicitNets(t *testing.T) {
	d := mustElab(t, `
module s(input wire i); endmodule
module top;
  s u (.i(outer));
  if (1) begin : g
    assign mine = 1'b0;
    assign outer = 1'b0;
    s v (.i(also));
  end
endmodule`, Options{Tops: []string{"top"}})
	names := func(path string) (out string) {
		for _, n := range d.Find(path).ImplicitNets {
			out += n.Name + " "
		}
		return out
	}
	if got := names("top"); got != "outer " {
		t.Errorf("top: %q", got)
	}
	if got := names("top.g"); got != "mine also " {
		t.Errorf("top.g: %q", got)
	}
}
