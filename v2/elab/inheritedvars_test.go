package elab

import (
	"sort"
	"strings"
	"testing"
)

// An instance takes from the loops around it only the genvars of its own
// definition, which a recursive definition has around its instances; a block
// takes all of its parent's and adds its own (LRM 27.4).
func TestInstancesInheritOnlyTheirOwnGenvars(t *testing.T) {
	src := `module leaf; endmodule
module rec #(parameter int D = 2);
  for (genvar r = 0; r < 1; r++) begin : rg
    if (D > 0) begin : more
      rec #(D-1) sub();
    end
  end
endmodule
module mid;
  for (genvar j = 0; j < 2; j++) begin : mg
    leaf l();
  end
endmodule
module top;
  for (genvar i = 0; i < 2; i++) begin : g
    mid m();
    leaf l();
  end
  rec r();
endmodule
`
	d, _ := elaborate(t, src, Options{Tops: []string{"top"}})
	vars := func(path string) string {
		n := d.Find(path)
		if n == nil {
			t.Fatalf("no node %s", path)
		}
		var names []string
		for sym := range n.Env.Genvars.All() {
			names = append(names, sym.Name)
		}
		sort.Strings(names)
		return strings.Join(names, ",")
	}
	for path, want := range map[string]string{
		"top.g[1]":                   "i",
		"top.g[1].m":                 "",
		"top.g[1].l":                 "",
		"top.g[1].m.mg[0]":           "j",
		"top.g[1].m.mg[0].l":         "",
		"top.r.rg[0].more":           "r",
		"top.r.rg[0].more.sub":       "r",
		"top.r.rg[0].more.sub.rg[0]": "r",
	} {
		if got := vars(path); got != want {
			t.Errorf("%s: genvars %q, want %q", path, got, want)
		}
	}
}
