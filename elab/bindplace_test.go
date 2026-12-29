package elab

import (
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/sema"
)

// treeRow is a design, its instances below top, and the lines of its errors. Both
// are what slang gives, but where differs says why not.
type treeRow struct {
	name, src, tree string
	want            []int
	differs         string
}

func checkTreeRows(t *testing.T, rows []treeRow) {
	t.Helper()
	for _, r := range rows {
		for _, off := range []bool{false, true} {
			d, ds := elaborate(t, r.src, Options{CheckAssignments: true, DisableSharing: off, Tops: []string{"top"}})
			var paths []string
			d.Walk(func(n *Node) bool {
				if n.Kind == KindInstance && n.Parent != nil {
					paths = append(paths, strings.TrimPrefix(n.Path(), "top."))
				}
				return true
			})
			slices.Sort(paths)
			if got := strings.Join(paths, " "); got != r.tree {
				t.Errorf("%s (sharing off %v): instances %q, want %q", r.name, off, got, r.tree)
			}
			c := sema.NewCompilation(sema.Options{})
			c.AddFile(d.Comp.Files()[0])
			var lines []int
			for _, x := range append(ds, c.Model().CheckNames()...) {
				lines = append(lines, x.Range.Line+1)
			}
			slices.Sort(lines)
			if !slices.Equal(lines, r.want) {
				t.Errorf("%s (sharing off %v): errors on lines %v, want %v\n%v", r.name, off, lines, r.want, ds)
			}
		}
	}
}

// externRows are nested elements with a "(.*)" header, whose parameters and ports are
// those of the extern declaration (LRM 23.5): what rules out an implicit instance
// is read there (LRM 23.4, 6.20.1, 23.2.2.1).
var externRows = []treeRow{
	{"a parameter with no default", "module top; extern module i #(parameter int P)(); module i(.*); $error(\"i\"); endmodule endmodule", "", nil, ""},
	{"a type parameter with no default", "module top; extern module i #(parameter type T)(); module i(.*); T x; $error(\"i\"); endmodule endmodule", "", nil, ""},
	{"null ports", "module top; extern module i(,); module i(.*); $error(\"i\"); endmodule endmodule", "", nil, ""},
	{"ports", "module top; extern module i(input a); module i(.*); $error(\"i\"); endmodule endmodule", "", nil, ""},
	{"ports declared in the body", "module top; extern module i(a); module i(.*); input a; $error(\"i\"); endmodule endmodule", "", nil, ""},
	{"a default", "module top; extern module i #(parameter int P = 1)(); module i(.*); endmodule endmodule", "i", nil, "slang makes no implicit instance of a module with an extern declaration"},
	{"nothing", "module top; extern module i(); module i(.*); endmodule endmodule", "i", nil, "slang makes no implicit instance of a module with an extern declaration"},
	{"each its own declaration", "module a; extern module i(); module i(.*); endmodule endmodule module b; extern module i(input x); module i(.*); $error(\"i\"); endmodule endmodule\nmodule top; a x(); b y(); endmodule", "x x.i y", nil, "slang makes no implicit instance of a module with an extern declaration"},
	{"a null port connected by order", "extern module d(,); module d(.*); endmodule\nmodule top; d u(,); endmodule", "u", nil, ""},
}

func TestImplicitInstanceOfAnExternHeader(t *testing.T) { checkTreeRows(t, externRows) }

// placeRows write a directive in a module, interface or generate block: it is
// applied if that is in the design, which another directive may see to, and
// clashes with itself where it is there twice for one target (LRM 23.11, 23.4,
// 27.5).
var placeRows = []treeRow{
	{"no instance, in a block", "module chk; endmodule module leaf; endmodule\nmodule top; leaf l(); module n; bind leaf chk c(); endmodule if (0) n u(); endmodule", "l", nil, ""},
	{"no instance, for its port", "module chk; endmodule module leaf; endmodule\nmodule top; leaf l(); module n(input a); bind top.l chk c(); endmodule endmodule", "l", nil, ""},
	{"no instance, for its parameter", "module chk; endmodule module leaf; endmodule\nmodule z #(int P); bind leaf chk c(); endmodule\nmodule top; leaf l(); endmodule", "l", nil, ""},
	{"no instance, an unknown target", "module chk; endmodule module leaf; endmodule\nmodule top; leaf l(); module n; bind nope chk c(); endmodule if (0) n u(); endmodule", "l", nil, ""},
	{"an instance", "module chk; endmodule module leaf; endmodule\nmodule top; leaf l(); module n; bind leaf chk c(); endmodule n u(); endmodule", "l l.c u", nil, ""},
	{"an implicit instance", "module chk; endmodule module leaf; endmodule\nmodule top; leaf l(); module n; bind leaf chk c(); endmodule endmodule", "l l.c n", nil, ""},
	{"an interface", "module chk; endmodule module leaf; endmodule\ninterface f; bind leaf chk c(); endinterface\nmodule top; leaf l(); f i(); endmodule", "i l l.c", nil, ""},
	{"an instance that a bind makes", "module chk; endmodule module leaf; endmodule\nmodule h; bind leaf chk c(); endmodule\nmodule top; leaf l(); endmodule bind top h x();", "l l.c x", nil, ""},
	{"through two binds", "module chk; endmodule module leaf; endmodule\nmodule h1; bind top h2 y(); endmodule module h2; bind leaf chk c(); endmodule\nmodule top; leaf l(); endmodule bind top h1 x();", "l l.c x y", nil, ""},
	{"an implicit instance in what a bind makes", "module chk; endmodule module leaf; endmodule\nmodule h; module n; bind leaf chk c(); endmodule endmodule\nmodule top; leaf l(); endmodule bind top h x();", "l l.c x x.n", nil, ""},
	{"each needs the other", "module chk; endmodule module leaf; endmodule\nmodule h1; bind top h2 y(); endmodule module h2; bind top h1 z(); endmodule\nmodule top; leaf l(); endmodule", "l", nil, ""},
	{"two instances that a bind makes", "module chk; endmodule module leaf; endmodule\nmodule h;\nbind leaf chk c(); endmodule\nmodule top; leaf l(); endmodule bind top h x(), y();", "l l.c x y", []int{3}, ""},
	{"into a nested module, in a loop", "module chk; endmodule\nmodule top; module k; endmodule k z(); for (genvar g=0; g<2; g++) begin\nbind k chk c(); end endmodule", "z z.c", []int{3}, ""},
	{"into a nested module, from two instances", "module chk; endmodule\nmodule top; module k; endmodule k z(); module i;\nbind k chk c(); endmodule i x(), y(); endmodule", "x y z z.c", []int{3}, ""},
	{"into a nested module, from two instances further in", "module chk; endmodule\nmodule top; module k; endmodule k z(); module i; module j;\nbind k chk c(); endmodule j a(), b(); endmodule i x(); endmodule", "x x.a x.b z z.c", []int{3}, ""},
	{"into the nested module of each outer instance", "module chk; endmodule\nmodule o; module k; endmodule k z(); bind k chk c(); endmodule\nmodule top; o a(); o b(); endmodule", "a a.z a.z.c b b.z b.z.c", nil, ""},
	{"into that of one outer instance", "module chk; endmodule\nmodule o #(int P=0); module k; endmodule k z(); if (P) begin bind k chk c(); end endmodule\nmodule top; o #(1) a(); o #(0) b(); endmodule", "a a.z a.z.c b b.z", nil, ""},
	{"of another outer instance", "module chk; endmodule\nmodule o; module k; endmodule k z();\nbind k : top.a.z chk c(); endmodule\nmodule top; o a(); o b(); endmodule", "a a.z a.z.c b b.z", []int{3}, "slang reports it for each instance"},
	{"nested with no instance, in a loop", "module chk; endmodule\nmodule top; module k(input a); endmodule for (genvar g=0; g<2; g++) begin bind k chk c(); end endmodule", "", nil, ""},
}

func TestBindPlaces(t *testing.T) { checkTreeRows(t, placeRows) }

// rootRows begin a target with "$root" (LRM 23.3.1, A.9.3), which changes nothing in
// what the rules of LRM 23.11 say of it.
var rootRows = []treeRow{
	{"an instance", "module chk; endmodule module leaf; endmodule\nmodule top; leaf u(); endmodule\nbind $root.top.u chk c();", "u u.c", nil, ""},
	{"a top", "module chk; endmodule module leaf; endmodule\nmodule top; leaf u(); endmodule\nbind $root.top chk c();", "c u", nil, ""},
	{"in a list", "module chk; endmodule module leaf; endmodule\nmodule top; leaf u(); leaf v(); endmodule\nbind leaf : top.u, $root.top.v chk c();", "u u.c v v.c", nil, ""},
	{"an element of an array", "module chk; endmodule module leaf; endmodule\nmodule top; leaf l[2](); endmodule\nbind $root.top.l[1] chk c();", "l[0] l[1] l[1].c", nil, ""},
	{"where the top's name is another's", "module chk; endmodule module leaf; endmodule\nmodule top; leaf u(); module n; module top; endmodule bind $root.top.u chk c(); endmodule endmodule", "n n.top u u.c", nil, ""},
	{"a clash", "module chk; endmodule module leaf; endmodule\nmodule top; leaf u(); endmodule\nbind $root.top.u chk c();\nbind top.u chk c();", "u u.c u.c", []int{4}, ""},
	{"a clash in the target", "module chk; endmodule module leaf; int c; endmodule\nmodule top; leaf u(); endmodule\nbind $root.top.u chk c();", "u u.c", []int{3}, ""},
	{"into an interface", "module chk; endmodule interface f; endinterface\nmodule top; f u(); endmodule\nbind $root.top.u chk c();", "u u.c", []int{3}, ""},
	{"underneath", "module chk; endmodule module leaf; endmodule\nmodule top; leaf u(); endmodule bind top.u leaf k();\nbind $root.top.u.k chk c();", "u u.k", []int{3}, ""},
	{"repeated", "module chk; endmodule module leaf; endmodule\nmodule o;\nbind $root.top.u chk c(); endmodule\nmodule top; leaf u(); o a(); o b(); endmodule", "a b u u.c", []int{3}, ""},
	{"unknown", "module chk; endmodule module leaf; endmodule\nmodule top; leaf u(); endmodule\nbind $root.top.nope chk c();", "u", []int{3}, ""},
	{"not from the root", "module chk; endmodule module leaf; endmodule\nmodule top; leaf u(); endmodule\nbind $root.u chk c();", "u", []int{3}, ""},
}

func TestBindTargetFromRoot(t *testing.T) { checkTreeRows(t, rootRows) }

// takenRows bind an instance whose name the target has by an import of that name or
// as an implicit net (LRM 23.11, 26.3, 6.10).
var takenRows = []treeRow{
	{"an import", "package p; int c; endpackage module chk; endmodule module m; import p::c; endmodule\nmodule top; m u(); endmodule\nbind top.u chk c();", "u u.c", []int{3}, ""},
	{"an import, by the module", "package p; int c; endpackage module chk; endmodule module m; import p::c; endmodule\nmodule top; m u(); endmodule\nbind m chk c();", "u u.c", []int{3}, ""},
	{"an implicit net", "module chk; endmodule module m; assign c = 1; endmodule\nmodule top; m u(); endmodule\nbind top.u chk c();", "u u.c", []int{3}, ""},
	{"an implicit net, by the module", "module chk; endmodule module m; assign c = 1; endmodule\nmodule top; m u(); m v(); endmodule\nbind m chk c();", "u u.c v v.c", []int{3}, ""},
	{"an implicit net of a port connection", "module chk; endmodule module s(input a); endmodule module m; s x(.a(c)); endmodule\nmodule top; m u(); endmodule\nbind top.u chk c();", "u u.c u.x", []int{3}, ""},
	{"a wildcard import", "package p; int c; endpackage module chk; endmodule module m; import p::*; endmodule\nmodule top; m u(); endmodule\nbind top.u chk c();", "u u.c", nil, ""},
	{"an import of the compilation unit", "package p; int c; endpackage import p::c; module chk; endmodule module m; endmodule\nmodule top; m u(); endmodule\nbind top.u chk c();", "u u.c", nil, ""},
	{"an import of another name", "package p; int d; endpackage module chk; endmodule module m; import p::d; endmodule\nmodule top; m u(); endmodule\nbind m chk c();", "u u.c", nil, ""},
	{"a net of a generate block", "module chk; endmodule module m; if (1) begin : g assign c = 1; end endmodule\nmodule top; m u(); endmodule\nbind top.u chk c();", "u u.c", nil, ""},
}

func TestBindNameTaken(t *testing.T) { checkTreeRows(t, takenRows) }

// copyRows bind an instance of a module that is there already: what is added to one
// instance is not added to another.
var copyRows = []treeRow{
	{"into the only instance of its own module", "module leaf; endmodule\nmodule top; leaf u(); endmodule bind top.u leaf k();", "u u.k", nil, ""},
	{"after another", "module chk; endmodule module leaf; endmodule\nmodule top; leaf u(); endmodule bind top.u chk c(); bind top leaf k();", "k u u.c", nil, ""},
	{"of the module around the target", "module leaf; endmodule module h; leaf l(); endmodule\nmodule top; h a(); endmodule bind top.a.l leaf c(); bind top h d();", "a a.l a.l.c d d.l", nil, ""},
}

func TestBindDoesNotChangeOtherInstances(t *testing.T) { checkTreeRows(t, copyRows) }
