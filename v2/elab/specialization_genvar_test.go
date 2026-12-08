package elab

import "testing"

// A generate loop around an instance does not make its copies differ, while a
// loop of the module's own still does.
func TestSpecializationKeyIgnoresTheParentsGenvars(t *testing.T) {
	d, ds := elaborate(t, `module leaf #(parameter W = 4);
  logic [W-1:0] a;
  for (genvar j = 0; j < 2; j++) begin : own
    logic [j:0] b;
  end
endmodule
module top;
  for (genvar i = 0; i < 3; i++) begin : g
    leaf u ();
  end
endmodule`, Options{CheckAssignments: true})
	if len(ds) != 0 {
		t.Fatalf("diagnostics: %v", ds)
	}
	leaves, blocks := map[string]bool{}, map[string]bool{}
	n := 0
	d.Walk(func(x *Node) bool {
		switch {
		case x.Kind == KindInstance && x.Def.Name == "leaf":
			leaves[x.SpecializationKey()] = true
			n++
		case x.Kind == KindBlock && x.Parent.Kind == KindInstance && x.Parent.Def.Name == "leaf":
			blocks[x.SpecializationKey()] = true
		}
		return true
	})
	if n != 3 || len(leaves) != 1 || len(blocks) != 2 {
		t.Errorf("%d instances with %d keys, blocks with %d keys; want 3, 1 and 2", n, len(leaves), len(blocks))
	}
}
