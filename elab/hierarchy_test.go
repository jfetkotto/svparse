package elab

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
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

// The same, for a name the check only looks up in the design (LRM 23.6): the
// copy under b reaches a cfg with no member s, the one under a does not. A
// name that stays in the instance (its own generate block) is still checked
// once per key.
func TestMissingHierarchicalNameCheckedInEveryCopy(t *testing.T) {
	const src = `module has; logic s; endmodule
module hasnt; endmodule
module sub (input logic x); endmodule
module user; if (1) begin : g logic q; end sub k1 (.x(cfg.s)); sub k2 (.x(g.q)); endmodule
module a; has cfg (); user u (); endmodule
module b; hasnt cfg (); user u (); endmodule
module top; a x (); b y (); endmodule`
	_, ds := elaborate(t, src, Options{CheckAssignments: true})
	var got []string
	for _, d := range ds {
		if d.Code == diag.CodeUndeclared {
			got = append(got, d.Message)
		}
	}
	if len(got) != 1 || !strings.Contains(got[0], "cfg.s") {
		t.Errorf("want cfg.s reported once, for the copy under b, got %v", ds)
	}
	user := &Node{Kind: KindInstance, Name: "u", Def: &sema.Definition{Name: "user"}}
	block := &Node{Kind: KindBlock, Name: "g", Parent: user}
	user.Children = []*Node{block}
	e := &elaborator{}
	if !e.withinInstance(user, []string{"g", "q"}) || !e.withinInstance(block, []string{"user", "r"}) {
		t.Error("a name through the instance's own generate block, or its definition's name, leaves it")
	}
	if e.withinInstance(block, []string{"u", "r"}) {
		t.Error("a name starting with the instance's own name stays in it, though the key does not hold that name")
	}
}

// A name that starts with the name of the instance it is used in reaches that
// instance only where the instance has that name (LRM 23.8): under y, u1 is
// the hasnt instance beside it, whichever copy of user is checked first.
func TestOwnInstanceNameCheckedInEveryCopy(t *testing.T) {
	const mods = `module hasnt; endmodule
module sink (input logic x); endmodule
module user; logic s; sink k (.x(u1.s)); endmodule
module a; user u1 (); endmodule
module b; hasnt u1 (); user u2 (); endmodule
`
	for _, top := range []string{"module top; a x (); b y (); endmodule", "module top; b y (); a x (); endmodule"} {
		_, ds := elaborate(t, mods+top, Options{CheckAssignments: true})
		n := 0
		for _, d := range ds {
			if d.Code == diag.CodeUndeclared && strings.Contains(d.Message, "u1.s") {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s: want u1.s reported once, got %v", top, ds)
		}
	}
}
