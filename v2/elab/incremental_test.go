package elab

import (
	"context"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
	"github.com/jfetkotto/svparse/v2/sema"
)

// editor stands for what an editor does: keep the trees of the files that did
// not change, parse the ones that did, continue the compilation and elaborate
// with what the last elaboration kept.
type editor struct {
	srcs  map[string]string
	trees map[string]*ast.File
	text  map[*ast.File]string
	comp  *sema.Compilation
	last  *Design
}

func newEditor(srcs map[string]string) *editor {
	e := &editor{srcs: map[string]string{}, trees: map[string]*ast.File{}, text: map[*ast.File]string{}}
	for k, v := range srcs {
		e.srcs[k] = v
	}
	return e
}

func (ed *editor) files() []*ast.File {
	var names []string
	for n := range ed.srcs {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []*ast.File
	for _, n := range names {
		f := ed.trees[n]
		if f == nil || ed.text[f] != ed.srcs[n] {
			toks, _ := preprocessor.Preprocess(n, ed.srcs[n], nil)
			f, _ = parser.Parse(n, toks)
			ed.trees[n], ed.text[f] = f, ed.srcs[n]
		}
		out = append(out, f)
	}
	return out
}

// elaborate elaborates the files as they are, continuing the last compilation
// and design, and also from nothing, and returns both.
func (ed *editor) elaborate(opts Options) (inc *Design, incDiags []diag.Diagnostic, scratch *Design, scratchDiags []diag.Diagnostic) {
	files := ed.files()
	c := sema.NewCompilationFrom(ed.comp, sema.Options{})
	s := sema.NewCompilation(sema.Options{})
	for _, f := range files {
		c.AddFile(f)
		s.AddFile(f)
	}
	o := opts
	o.Previous = ed.last
	inc, incDiags = Elaborate(context.Background(), c, o)
	scratch, scratchDiags = Elaborate(context.Background(), s, opts)
	ed.comp, ed.last = c, inc
	return
}

func splitModules(src string) map[string]string {
	out := map[string]string{}
	for i, part := range strings.SplitAfter(src, "endmodule\n") {
		if strings.TrimSpace(part) != "" {
			out[fmt.Sprintf("f%02d.sv", i)] = part
		}
	}
	return out
}

var moduleEdits = []func(string, *rand.Rand) string{
	func(s string, _ *rand.Rand) string { return strings.Replace(s, "endmodule", "logic zz; endmodule", 1) },
	func(s string, _ *rand.Rand) string {
		return strings.Replace(s, "endmodule", "localparam int QQ = 3; endmodule", 1)
	},
	func(s string, _ *rand.Rand) string {
		return strings.Replace(s, "endmodule", "assign v = v; wire w9 = v[0 +: 0]; endmodule", 1)
	},
	func(s string, _ *rand.Rand) string {
		return strings.Replace(s, "endmodule", "logic [3:0] p4; logic [7:0] p8; assign p4 = p8 & p4; endmodule", 1)
	},
	func(s string, r *rand.Rand) string {
		return strings.Replace(s, "parameter int C = 1", fmt.Sprintf("parameter int C = %d", r.Intn(4)), 1)
	},
	func(s string, _ *rand.Rand) string {
		return strings.Replace(s, "endmodule", "wire w8 = v[0 +: p::K - 2]; endmodule", 1)
	},
	func(s string, _ *rand.Rand) string { return strings.Replace(s, "wire w8 = v[0 +: p::K - 2];", "", 1) },
	func(s string, _ *rand.Rand) string { return strings.Replace(s, "logic zz; ", "", 1) },
	func(s string, _ *rand.Rand) string { return strings.Replace(s, "wire w9 = v[0 +: 0];", "", 1) },
}

// TestIncrementalElaborationMatchesScratch edits a design a file at a time and
// requires each elaboration, which takes what the last found, to give the design
// and diagnostics that elaborating from nothing does.
func TestIncrementalElaborationMatchesScratch(t *testing.T) {
	replayed := 0
	for seed := int64(0); seed < 60; seed++ {
		rng := rand.New(rand.NewSource(seed))
		srcs := splitModules(randomDesign(rng))
		srcs["pkg.sv"] = "package p; parameter int K = 3; endpackage\n"
		ed := newEditor(srcs)
		opts := Options{CheckAssignments: seed%2 == 0}
		for step := 0; step < 8; step++ {
			inc, ids, scr, sds := ed.elaborate(opts)
			if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
				t.Fatalf("seed %d step %d: incremental elaboration differs from scratch:\n%s", seed, step, firstDifference(b, a))
			}
			replayed += inc.replayed
			// Edit one file; or two, or add and remove one.
			names := make([]string, 0, len(ed.srcs))
			for n := range ed.srcs {
				names = append(names, n)
			}
			sort.Strings(names)
			n := names[rng.Intn(len(names))]
			switch {
			case rng.Intn(9) == 0 && len(names) > 3 && n != "pkg.sv":
				delete(ed.srcs, n)
			case n == "pkg.sv":
				ed.srcs[n] = fmt.Sprintf("package p; parameter int K = %d; endpackage\n", rng.Intn(5))
			default:
				ed.srcs[n] = moduleEdits[rng.Intn(len(moduleEdits))](ed.srcs[n], rng)
			}
		}
	}
	if replayed == 0 {
		t.Error("nothing was taken from the elaboration before")
	}
	t.Logf("%d bodies replayed", replayed)
}

// A design left by other options says nothing about what these find.
func TestIncrementalElaborationIgnoresOtherOptions(t *testing.T) {
	src := "module a; logic [3:0] x; logic [7:0] y; assign x = y & x; wire w = x[0 +: 0]; endmodule\nmodule top; a u(); a v(); endmodule\n"
	ed := newEditor(map[string]string{"a.sv": src})
	ed.elaborate(Options{CheckAssignments: false})
	inc, ids, scr, sds := ed.elaborate(Options{CheckAssignments: true})
	if a, b := Dump(inc, ids), Dump(scr, sds); a != b || inc.replayed != 0 {
		t.Fatalf("replayed %d bodies found with other options:\n%s", inc.replayed, firstDifference(b, a))
	}
}
