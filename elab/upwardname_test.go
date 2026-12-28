package elab

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/sema"
)

// An instance above that lacks what a name goes on to is passed over, and so is the
// module itself by its own name: the search goes on further up (LRM 23.8 steps b
// and c). A name is missing only if nothing above has it.
func TestUpwardNameIsLookedForFurtherUp(t *testing.T) {
	for _, r := range []struct {
		name, src string
		want      int
	}{
		{"a named block above, and a nested module", "module g; initial begin : f int y; end h u(); endmodule module h; initial f.y = 1; module f; int y; endmodule f u3(); endmodule", 0},
		{"a task above, and a nested module", "module g; task f; int y; endtask h u(); endmodule module h; initial f.y = 1; module f; int y; endmodule f u3(); endmodule", 0},
		{"the second instance above", "module r1; int y; endmodule module r2; int z; endmodule module s; int q; initial q = k.y; endmodule module p; r2 k(); s u(); endmodule module t; r1 k(); p u(); endmodule", 0},
		{"an instance above of the name of the module", "module f; e a(); endmodule module e; int x; module a; int y; int q; initial q = a.a.y; endmodule endmodule", 0},
		{"an instance of another module above, of the name of a nested one", "module r; int y; endmodule module t; r n(); s u(); endmodule module s; module n; int q; initial q = n.y; endmodule endmodule", 0},
		{"an instance of another module above, of the name of the module", "module r; int y; endmodule module t; r n(); if (1) begin : g n u(); end endmodule module n; int q; initial q = n.y; endmodule", 0},
		{"missing from the module itself, a top", "module top; int q; initial q = top.y; endmodule", 1},
		{"missing from the module itself", "module s; int q; initial q = s.y; endmodule module top; s u(); endmodule", 1},
		{"missing from the only instance above", "module r2; int z; endmodule module s; int q; initial q = k.y; endmodule module p; r2 k(); s u(); endmodule", 1},
		{"missing further in", "module r2; int z; endmodule module s; int q; initial q = t.k.y; endmodule module t; r2 k(); s u(); endmodule", 1},
		{"a top-level module of the name of a nested one", "module a; if (1) begin : d int x; end endmodule module c; module a; int x; initial a.d.x = 1; endmodule endmodule", 0},
		{"a top-level module that lacks it too", "module a; int q; endmodule module c; module a; int x; initial a.d = 1; endmodule endmodule", 1},
		{"a nested module with no instance of its name, and a top-level one", "module c; int y; endmodule module e; int q; initial q = c.y; module c; int y; endmodule c u(); endmodule", 0},
		{"a nested module with no instance of its name", "module e; int q; initial q = c.y; module c; int y; endmodule c u(); endmodule", 1},
		{"a nested module with no instance of its name, and a task above", "module g; task f; int y; endtask h u(); endmodule module h; int q; initial q = f.y; module f; int y; endmodule f v(); endmodule", 0},
		{"missing, with a bind of another name", "module chk; endmodule module top; int q; initial q = top.y; endmodule bind top chk c();", 1},
	} {
		for _, off := range []bool{false, true} {
			d, ds := elaborate(t, r.src, Options{CheckAssignments: true, DisableSharing: off})
			c := sema.NewCompilation(sema.Options{})
			c.AddFile(d.Comp.Files()[0])
			if ds = append(ds, c.Model().CheckNames()...); len(ds) != r.want {
				t.Errorf("%s (sharing off %v): %d errors, want %d\n%v", r.name, off, len(ds), r.want, ds)
			}
		}
	}
}

// What is above an instance decides on a name that starts with the name of its
// module, so an edit there must not leave what was found before.
func TestIncrementalElaborationUpwardNames(t *testing.T) {
	ed := newEditor(map[string]string{
		"n.sv": "module n; int q; initial q = n.y; endmodule\n",
		"r.sv": "module r; int y; endmodule\nmodule s; int z; endmodule\n", "top.sv": "",
	})
	for step, above := range []string{"r n();", "s n();", "", "r n();", "s n(); if (1) begin : n2 end"} {
		ed.srcs["top.sv"] = "module top; " + above + " if (1) begin : g n u(); end endmodule\n"
		inc, ids, scr, sds := ed.elaborate(Options{CheckAssignments: true, Tops: []string{"top"}})
		if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
			t.Fatalf("step %d: not what elaborating from nothing gives:\n%s", step, firstDifference(b, a))
		}
		if want := above != "r n();"; (len(sds) > 0) != want {
			t.Errorf("step %d: errors %v", step, sds)
		}
	}
}

// So does a top-level module of the name in another file.
func TestIncrementalElaborationTopLevelNames(t *testing.T) {
	ed := newEditor(map[string]string{
		"e.sv": "module e; int q; initial q = c.y; module c; int y; endmodule c u(); endmodule\n", "c.sv": "",
	})
	for step, r := range []struct {
		src  string
		want int
	}{{"module c; int y; endmodule\n", 0}, {"module c; int z; endmodule\n", 1}, {"", 1}, {"module c; int y; endmodule\n", 0}} {
		ed.srcs["c.sv"] = r.src
		inc, ids, scr, sds := ed.elaborate(Options{CheckAssignments: true, Tops: []string{"e"}})
		if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
			t.Fatalf("step %d: not what elaborating from nothing gives:\n%s", step, firstDifference(b, a))
		}
		if len(sds) != r.want {
			t.Errorf("step %d: errors %v, want %d", step, sds, r.want)
		}
	}
}
