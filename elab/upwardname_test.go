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

// A hierarchical name begins in the innermost scope around it that has its first name,
// blocks and subroutines included (LRM 23.8 step a, 23.9), at the instance or module
// of that name above, or after $root (LRM 23.6).
func TestHierarchicalNameBeginsWhereItIsWritten(t *testing.T) {
	for _, r := range []struct {
		name, src string
		want      int
	}{
		{"a block in a block, and a nested module above", "module top; module i; endmodule i u(); sub s(); endmodule module sub; initial begin : b begin : i int x; i.x = 2; end end endmodule", 0},
		{"a block in a task, and a nested module above", "module top; module i(input logic z); endmodule sub s(); endmodule module sub; task t; begin : i int x; i.x = 2; end endtask endmodule", 0},
		{"a block, and the instance itself", "module top; sub u(); endmodule module sub; initial begin : u int x; u.x = 1; end endmodule", 0},
		{"a block in a block, and an instance above", "module o; endmodule module top; o i(); sub s(); endmodule module sub; initial begin : b begin : i int x; i.x = 2; end end endmodule", 0},
		{"a block in a method, and a nested module above", "module top; module i; endmodule i u(); sub s(); endmodule module sub; class k; function void f(); begin : i int x; i.x = 2; end endfunction endclass k h; endmodule", 0},
		{"a fork in a generate block, and a nested module above", "module top; module i; endmodule i u(); sub s(); endmodule module sub; if (1) begin : g initial fork : i int x; i.x = 2; join end endmodule", 0},
		{"a block in the module with the nested one", "module top; module i; endmodule i u(); initial begin : b begin : i int x; i.x = 2; end end endmodule", 0},
		{"a block in a nested module with no instance", "module top; module i; endmodule i u(); module n(input q); initial begin : b begin : i int x; i.x = 2; end end endmodule endmodule", 0},
		{"a block beside the reference", "module top; module i; endmodule i u(); sub s(); endmodule module sub; initial begin : b begin : i int x; end begin : j i.x = 2; end end endmodule", 0},
		{"the example of LRM 23.9, and an instance above", "module o; endmodule module top; o b(); sub s(); endmodule module sub; task t; begin : b int r; t.b.r = 0; b.r = 1; end endtask endmodule", 0},
		{"a block, from outside it", "module top; module i; endmodule i u(); sub s(); endmodule module sub; initial begin : b begin : i int x; end i.x = 3; end endmodule", 0},
		{"missing from a nested module by its own name", "module d; module n; int y; int z; initial z = n.x; endmodule n u(); endmodule", 1},
		{"missing from it, written", "module d; module n; int y; initial n.x = 1; endmodule n u(); endmodule", 1},
		{"in a nested module by its own name", "module d; module n; int y; int z; initial z = n.y; endmodule n u(); endmodule", 0},
		{"missing from it, in a task", "module d; module n; int y; task t; n.x = 1; endtask endmodule n u(); endmodule", 1},
		{"missing from it, in a function", "module d; module n; int y; function void t; n.x = 1; endfunction endmodule n u(); endmodule", 1},
		{"missing from it, in a named block", "module d; module n; int y; initial begin : q n.x = 1; end endmodule n u(); endmodule", 1},
		{"missing from it, from an instance inside", "module m; int z; initial z = n.x; endmodule module d; module n; int y; m v(); endmodule n u(); endmodule", 1},
		{"in it, from an instance inside", "module m; int z; initial z = n.y; endmodule module d; module n; int y; m v(); endmodule n u(); endmodule", 0},
		{"missing from a generate block of it", "module d; module n; int y; int z; if (1) begin : g int w; end initial z = n.g.w2; endmodule n u(); endmodule", 1},
		{"in a generate block of it", "module d; module n; int y; int z; if (1) begin : g int w; end initial z = n.g.w; endmodule n u(); endmodule", 0},
		{"missing from a nested program", "module d; program n; int y; initial n.x = 1; endprogram n u(); endmodule", 1},
		{"missing from a nested interface", "module d; interface n; int y; initial n.x = 1; endinterface n u(); endmodule", 1},
		{"in an instance above of the same name", "module e; int x; endmodule module d; module n; int y; initial n.x = 1; endmodule n u(); endmodule module t; e n(); d v(); endmodule", 0},
		{"missing from a nested module, from the root", "module d; module n; int y; endmodule n u(); initial $root.d.n.x = 1; endmodule", 1},
		{"missing from an implicit instance, from the root", "module d; module n; int y; endmodule initial $root.d.n.x = 1; endmodule", 1},
		{"in an implicit instance, from the root", "module d; module n; int y; endmodule int z; initial z = $root.d.n.y; initial $root.d.n.y = 1; endmodule", 0},
		{"no instance of the name, from the root", "module d; module n; int y; endmodule n u(); int z; initial z = $root.d.n.y; endmodule", 1},
		{"missing from a top", "module d; int z; initial z = $root.d.q; endmodule", 1},
		{"in another top", "module d; int z; initial z = $root.e.q; endmodule module e; int q; endmodule", 0},
		{"missing from another top", "module d; int z; initial z = $root.e.q; endmodule module e; int r; endmodule", 1},
		{"from the root, a module that is no top", "module d; int z; initial z = $root.e.q; e u(); endmodule module e; int q; endmodule", 1},
		{"in a bound instance, from the root", "module chk; int q; endmodule module d; int z; initial z = $root.d.c.q; endmodule bind d chk c();", 0},
		{"missing from a bound instance, from the root", "module chk; int q; endmodule module d; int z; initial z = $root.d.c.r; endmodule bind d chk c();", 1},
		{"a member of a variable, from the root", "module d; struct {int a;} s; int z; initial begin z = $root.d.s.a; end endmodule", 0},
		{"missing from a named block, from the root", "module d; int z; initial begin : b int q; z = $root.d.b.q; z = $root.d.b.r; end endmodule", 1},
		{"a generate block that is not there, from the root", "module d; int z; if (0) begin : g int w; end else begin : h int w; end initial begin z = $root.d.g.v; end endmodule", 0},
		{"blocks of one name, the outer one has it", "module top; int r; initial begin : i int y; begin : i int x; r = i.y; end end endmodule", 0},
		{"a block of the name of the module, which has it", "module top; int y; int r; initial begin : top int x; r = top.y; end endmodule", 0},
		{"a nested module of the name of the module, which has it", "module top; m u(); endmodule module m; int z; module m; int q; initial q = m.z; endmodule endmodule", 0},
		{"a nested module of the name of the module, neither has it", "module top; m u(); endmodule module m; int z; module m; int q; initial q = m.y; endmodule endmodule", 1},
		{"a member of the return value", "module top; typedef struct { int a; } s_t; function s_t f(int v); f.a = v; if (v > 0) begin : g f.a = 2; end endfunction int q; initial q = f(1).a; endmodule", 0},
		{"a method of the return value", "module top; typedef int q_t[$]; function q_t f(int v); f.push_back(v); endfunction q_t q; initial q = f(1); endmodule", 0},
		{"a labelled block, and a nested module above", "module t; module i; endmodule s v(); endmodule module s; int r; initial begin : b i: begin int x; r = i.x; end end endmodule", 0},
		{"a labelled loop in a block", "module m; initial begin : b l: for (int i = 0; i < 2; i++) if (i > 0) disable m.b.l; end initial disable b.l; endmodule", 0},
		{"a labelled block, by its name", "module m; int r; initial l: begin int x; r = l.x; end initial r = l.x; endmodule", 0},
		{"a label and a block of one name", "module a; int r; initial begin : f begin : c end f: begin fork : c static int y; join r = f.c.y; end end endmodule", 0},
		{"a labelled block in the module", "module m; int r; initial l: begin int x; end initial r = m.l.x; endmodule", 0},
		{"no label of that name", "module m; int r; initial begin : b l: begin int x; end end initial r = b.k; endmodule", 1},
		{"in a bound instance", "module c; logic b; endmodule module n; endmodule module m; n n1(); initial m.n1.c1.b = 1; bind m.n1 c c1(); endmodule", 0},
		{"blocks of one name, none has it", "module top; int r; initial begin : i int y; begin : i int x; r = i.z; end end endmodule", 1},
		{"a bound instance of an unknown module", "module top; int r; initial r = $root.top.c.q; endmodule bind top nomod c();", 1},
		{"an instance in the module lacks it, one above has it", "module r1; int y; endmodule module r2; int z; endmodule module s; int q; r2 k(); initial q = k.y; endmodule module t; r1 k(); s u(); endmodule", 1},
		{"a top-level module that is only instantiated below", "module f; int y; endmodule module g; f u(); endmodule module t; int q; initial q = f.y; g v(); endmodule", 1},
	} {
		for _, off := range []bool{false, true} {
			if _, ds := elaborate(t, r.src, Options{CheckAssignments: true, DisableSharing: off}); len(ds) != r.want {
				t.Errorf("%s (sharing off %v): %d errors, want %d\n%v", r.name, off, len(ds), r.want, ds)
			}
		}
	}
}

// A block that lacks the name is passed over, so the answer may be in another file
// too, and so may that of a name from the root.
func TestIncrementalElaborationNamesPastABlock(t *testing.T) {
	for _, use := range []string{"begin : c int x; q = c.y; end", "q = $root.c.y;"} {
		ed := newEditor(map[string]string{"e.sv": "module e; int q; initial " + use + " endmodule\n", "c.sv": ""})
		for step, r := range []struct {
			src  string
			want bool
		}{{"module c; int y; endmodule\n", false}, {"module c; int z; endmodule\n", true}, {"module c; int y; endmodule\n", false}, {"module c; int z; endmodule\n", true}} {
			ed.srcs["c.sv"] = r.src
			inc, ids, scr, sds := ed.elaborate(Options{CheckAssignments: true})
			if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
				t.Fatalf("%s, step %d: not what elaborating from nothing gives:\n%s", use, step, firstDifference(b, a))
			}
			if len(sds) > 0 != r.want {
				t.Errorf("%s, step %d: errors %v", use, step, sds)
			}
		}
	}
}

// An instance may have the name of its nested module, where that is declared further
// out (LRM 23.4). It is of that module, not of a top-level one or an unknown one.
func TestInstanceCalledAsItsNestedModule(t *testing.T) {
	for _, r := range []struct {
		name, src string
		want      int
	}{
		{"in a generate block", "module e; int q; endmodule module c; module e(input z); int x; endmodule if (1) begin : d e e(1'b1); initial e.x = 1; end endmodule", 0},
		{"in another nested module", "module b; module c(input z); int x; endmodule module e; c c(1'b1); initial c.x = 1; endmodule endmodule", 0},
		{"a name it lacks", "module b; module c(input z); int x; endmodule module e; c c(1'b1); initial c.y = 1; endmodule endmodule", 1},
		{"a top of the name", "module a; initial g.x = 1; endmodule module e; module g; endmodule if (1) begin : c g g(); end endmodule module g; int x; endmodule", 0},
		{"no such module", "module b; if (1) begin : g c c(1'b1); end endmodule", 1},
		{"a module inside itself", "module b; if (1) begin : g b b(); end endmodule", 1},
	} {
		for _, off := range []bool{false, true} {
			if _, ds := elaborate(t, r.src, Options{CheckAssignments: true, DisableSharing: off}); len(ds) != r.want {
				t.Errorf("%s (sharing off %v): %d errors, want %d\n%v", r.name, off, len(ds), r.want, ds)
			}
		}
	}
}
