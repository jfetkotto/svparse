package elab

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// A name that leads into another instance has the type that instance's
// parameters give it (LRM 23.6, 23.8), not the declaring module's defaults.
func TestHierarchicalNameTypedByItsInstance(t *testing.T) {
	const leaf = "module leaf #(parameter int N = 4) (); int d [N]; endmodule\n"
	for _, c := range []struct {
		name, src string
		errors    int
	}{
		{"down, matching", leaf + "module top; leaf #(.N(8)) u (); int e [8]; initial e = u.d; endmodule", 0},
		{"down, not", leaf + "module top; leaf #(.N(8)) u (); int e [4]; initial e = u.d; endmodule", 1},
		{"two levels", leaf + "module wrap; leaf #(.N(8)) u (); endmodule\nmodule top; wrap w (); int e [8]; initial e = w.u.d; endmodule", 0},
		{"$root", leaf + "module top; leaf #(.N(8)) u (); int e [8]; initial e = $root.top.u.d; endmodule", 0},
		{"array element", leaf + "module top; leaf #(.N(8)) u [2] (); int e [4]; initial e = u[1].d; endmodule", 1},
		{"loop iteration", "module top; for (genvar i = 0; i < 2; i++) begin : g int d [4+4*i]; end\nint e [4]; initial e = g[1].d; endmodule", 1},
		{"upward", "module leaf; int f [4]; initial f = top.d; endmodule\nmodule top; int d [8]; leaf u (); endmodule", 1},
	} {
		_, ds := elaborate(t, c.src, Options{CheckAssignments: true})
		if len(ds) != c.errors {
			t.Errorf("%s: want %d errors, got %v", c.name, c.errors, ds)
		}
	}
}

// Copies with the same parameters are checked once (SpecializationKey), but
// not when they name something that differs between them: here only the
// second and third are wrong.
func TestUpwardNameCheckedInEveryCopy(t *testing.T) {
	const src = `module leaf;
  int four [4];
  initial four = holder.d;
endmodule
module top;
  for (genvar i = 0; i < 3; i++) begin : g
    if (1) begin : holder
      int d [4 + 4*i];
      leaf u ();
    end
  end
endmodule`
	_, ds := elaborate(t, src, Options{CheckAssignments: true})
	var got []string
	for _, d := range ds {
		if d.Code == diag.CodeIncompatibleTypes {
			got = append(got, d.Message)
		}
	}
	if len(got) != 2 || !strings.Contains(got[0]+got[1], "[0:11]") || !strings.Contains(got[0]+got[1], "[0:7]") {
		t.Errorf("want the second and third copies reported, got %v", ds)
	}
}
