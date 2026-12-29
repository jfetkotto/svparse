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
	replayed, taken := 0, 0
	for seed := int64(0); seed < 60; seed++ {
		rng := rand.New(rand.NewSource(seed))
		srcs := splitModules(randomDesign(rng))
		srcs["pkg.sv"] = "package p; parameter int K = 3; endpackage\n"
		srcs["gh.sv"] = "module ghosty #(parameter int G = 1)(); ghost g(); endmodule\n"
		srcs["top0.sv"] = "module top0; ghosty a(); ghosty b(); endmodule\n"
		ed := newEditor(srcs)
		opts := Options{CheckAssignments: seed%2 == 0}
		switch seed % 7 {
		case 3:
			opts.MaxDepth = 3 + rng.Intn(3)
		case 5:
			opts.MaxInstances = 40 + rng.Intn(120)
		}
		for step := 0; step < 8; step++ {
			inc, ids, scr, sds := ed.elaborate(opts)
			if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
				t.Fatalf("seed %d step %d: incremental elaboration differs from scratch:\n%s", seed, step, firstDifference(b, a))
			}
			checkLinks(t, fmt.Sprintf("seed %d step %d", seed, step), inc)
			replayed += inc.replayed
			taken += inc.taken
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
			case n == "gh.sv" || n == "top0.sv":
				if _, there := ed.srcs["ghost.sv"]; there {
					delete(ed.srcs, "ghost.sv")
				} else {
					ed.srcs["ghost.sv"] = "module ghost; endmodule\n"
				}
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
	if taken == 0 {
		t.Error("no instance took its children from the elaboration before")
	}
	t.Logf("%d bodies replayed, %d instances took their children", replayed, taken)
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

func splitDesign(src string) map[string]string {
	out := map[string]string{}
	rest, i := src, 0
	for strings.TrimSpace(rest) != "" {
		cut := len(rest)
		for _, end := range []string{"endmodule\n", "endinterface\n"} {
			if k := strings.Index(rest, end); k >= 0 && k+len(end) < cut {
				cut = k + len(end)
			}
		}
		out[fmt.Sprintf("g%02d.sv", i)] = rest[:cut]
		rest, i = rest[cut:], i+1
	}
	return out
}

// The same, for designs whose modules take interface ports, which are connected
// to instances that change from one edit to the next.
func TestIncrementalElaborationWithInterfaces(t *testing.T) {
	edits := []func(string, *rand.Rand) string{
		func(s string, _ *rand.Rand) string { return strings.Replace(s, "endmodule", "logic zz; endmodule", 1) },
		func(s string, _ *rand.Rand) string {
			return strings.Replace(s, "parameter int P = ", "parameter int P = 1 + ", 1)
		},
		func(s string, r *rand.Rand) string {
			return strings.Replace(s, "parameter int DW = 64", fmt.Sprintf("parameter int DW = %d", 8<<r.Intn(3)), 1)
		},
		func(s string, _ *rand.Rand) string {
			return strings.Replace(s, "logic [AW-1:0] addr;", "logic [AW-1:0] addr; logic extra;", 1)
		},
		func(s string, _ *rand.Rand) string {
			return strings.Replace(s, "endmodule", "wire w9 = s.addr[0 +: 0]; endmodule", 1)
		},
	}
	taken := 0
	for seed := int64(0); seed < 60; seed++ {
		rng := rand.New(rand.NewSource(seed))
		ed := newEditor(splitDesign(randomInterfaceDesign(rng)))
		opts := Options{CheckAssignments: seed%2 == 0}
		for step := 0; step < 8; step++ {
			inc, ids, scr, sds := ed.elaborate(opts)
			if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
				t.Fatalf("seed %d step %d: incremental elaboration differs from scratch:\n%s", seed, step, firstDifference(b, a))
			}
			checkLinks(t, fmt.Sprintf("seed %d step %d scratch", seed, step), scr)
			checkLinks(t, fmt.Sprintf("seed %d step %d", seed, step), inc)
			taken += inc.taken
			names := make([]string, 0, len(ed.srcs))
			for n := range ed.srcs {
				names = append(names, n)
			}
			sort.Strings(names)
			n := names[rng.Intn(len(names))]
			ed.srcs[n] = edits[rng.Intn(len(edits))](ed.srcs[n], rng)
		}
	}
	if taken == 0 {
		t.Error("no instance took its children from the elaboration before")
	}
	t.Logf("%d instances took their children", taken)
}

// An interface instance the look-ahead works out (an element of an array whose
// size is not constant here) finds the interface instance its port is
// connected to through the instance around it. When that instance is taken
// over by a later elaboration, its ports are connected to the later design's
// interface instances, and so must be what the look-ahead found.
func TestIncrementalElaborationLookAheadPorts(t *testing.T) {
	common := map[string]string{
		"a.sv": "interface bus #(parameter int W = 8); logic [W-1:0] d; endinterface\n",
		"b.sv": "interface wrap (bus p); endinterface\n",
		"d.sv": "module c (bus pp); g u (.gp(pp)); endmodule\n",
		"e.sv": "module top; bus #(4) s(); c k (.pp(s)); o z (); endmodule\n",
		"f.sv": "module o; endmodule\n",
	}
	cases := []struct{ name, g, extra string }{
		{"module port", "module g (bus gp); logic q; wrap w [q] (.p(gp)); logic [3:0] x; assign x = w.p.d; endmodule\n", ""},
		{"nested interface", "module g (bus gp); logic q; outer w [q] (.op(gp)); logic [3:0] x; assign x = w.i.p.d; endmodule\n",
			"interface outer (bus op); wrap i (.p(op)); endinterface\n"},
		{"generate block", "module g (bus gp); logic q; if (1) begin : b wrap w [q] (.p(gp)); logic [3:0] x; assign x = w.p.d; end endmodule\n", ""},
	}
	for _, tc := range cases {
		srcs := map[string]string{"c.sv": tc.g, "b2.sv": tc.extra}
		for k, v := range common {
			srcs[k] = v
		}
		ed := newEditor(srcs)
		opts := Options{Tops: []string{"top"}, CheckAssignments: true}
		taken := 0
		for step := 0; step < 3; step++ {
			inc, ids, scr, sds := ed.elaborate(opts)
			if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
				t.Fatalf("%s step %d: incremental elaboration differs from scratch:\n%s", tc.name, step, firstDifference(b, a))
			}
			checkLinks(t, fmt.Sprintf("%s step %d scratch", tc.name, step), scr)
			checkLinks(t, fmt.Sprintf("%s step %d", tc.name, step), inc)
			taken += inc.taken
			ed.srcs["f.sv"] = strings.Replace(ed.srcs["f.sv"], "endmodule", "logic zz; endmodule", 1)
		}
		if taken == 0 {
			t.Errorf("%s: no instance took its children from the elaboration before", tc.name)
		}
	}
}

// checkLinks requires the pointers of a design to stay inside it: a child's
// parent is the node that holds it, a generate block's instance environment is
// that of the instance around it, a port connected to an interface instance
// is connected to one of the design, a node the look-ahead made is held by its
// parent, and what the look-ahead found through a port is the environment of
// a node of the design or of one the look-ahead made.
func checkLinks(t *testing.T, name string, d *Design) {
	t.Helper()
	in := map[*Node]bool{}
	envs := map[*sema.Env]bool{}
	var shadows func(n *Node, f func(*Node))
	shadows = func(n *Node, f func(*Node)) {
		if n.ahead == nil {
			return
		}
		for _, s := range n.ahead.shadows {
			f(s)
			shadows(s, f)
		}
	}
	d.Walk(func(n *Node) bool {
		in[n] = true
		envs[n.Env] = true
		shadows(n, func(s *Node) { envs[s.Env] = true })
		return true
	})
	bad := 0
	report := func(format string, args ...any) {
		if bad++; bad <= 3 {
			t.Errorf("%s: "+format, append([]any{name}, args...)...)
		}
	}
	ahead := func(n *Node) {
		if n.ahead == nil {
			return
		}
		for _, s := range n.ahead.shadows {
			if s.Parent != n {
				report("look-ahead node %s of %s has another parent", s.Name, n.Path())
			}
		}
		for sym, env := range n.ahead.ports {
			if env != nil && !envs[env] {
				report("the look-ahead of %s found port %s connected to an interface instance that is not in the design", n.Path(), sym.Name)
			}
		}
	}
	d.Walk(func(n *Node) bool {
		ahead(n)
		shadows(n, ahead)
		return true
	})
	d.Walk(func(n *Node) bool {
		for _, c := range n.Children {
			if c.Parent != n {
				report("%s is held by %s but has another parent", c.Path(), n.Path())
			}
		}
		if n.Kind == KindBlock && n.Env != nil {
			inst := n.Parent
			for inst != nil && inst.Kind == KindBlock {
				inst = inst.Parent
			}
			if inst != nil && inst.Env != nil && n.Env.Instance != inst.Env {
				report("%s has the environment of another instance", n.Path())
			}
		}
		for i := range n.Ports {
			b := &n.Ports[i]
			if b.Interface != nil && !in[b.Interface] {
				report("port %s of %s is connected to an interface instance that is not in the design", b.Name, n.Path())
			}
			for _, el := range b.Elements {
				if el.Interface != nil && !in[el.Interface] {
					report("port %s of %s is connected to an interface instance that is not in the design", el.Name, n.Path())
				}
			}
		}
		return true
	})
}

// afterCalls is a context that ends after its Err has been asked n times.
type afterCalls struct {
	context.Context
	n int
}

func (c *afterCalls) Err() error {
	if c.n--; c.n < 0 {
		return context.Canceled
	}
	return nil
}

// An elaboration that is stopped midway leaves the design it was given as it
// was, and that design can still be given to the next.
func TestIncrementalElaborationStoppedLeavesThePreviousWhole(t *testing.T) {
	stopped := 0
	for seed := int64(0); seed < 30; seed++ {
		rng := rand.New(rand.NewSource(seed))
		ed := newEditor(splitModules(randomDesign(rng)))
		opts := Options{CheckAssignments: true}
		first, fds, _, _ := ed.elaborate(opts)
		before := Dump(first, fds)
		// Edit one file, then stop the elaboration after some number of checks.
		names := make([]string, 0, len(ed.srcs))
		for n := range ed.srcs {
			names = append(names, n)
		}
		sort.Strings(names)
		n := names[rng.Intn(len(names))]
		ed.srcs[n] = moduleEdits[0](ed.srcs[n], rng)
		files := ed.files()
		c := sema.NewCompilationFrom(ed.comp, sema.Options{})
		for _, f := range files {
			c.AddFile(f)
		}
		o := opts
		o.Previous = first
		d, _ := Elaborate(&afterCalls{context.Background(), 5 + rng.Intn(60)}, c, o)
		if d.Count == 0 {
			continue
		}
		stopped++
		if after := Dump(first, fds); after != before {
			t.Fatalf("seed %d: a stopped elaboration changed the design it was given:\n%s", seed, firstDifference(before, after))
		}
		checkLinks(t, fmt.Sprintf("seed %d previous", seed), first)
		ed.comp, ed.last = c, first
		inc, ids, scr, sds := ed.elaborate(opts)
		if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
			t.Fatalf("seed %d: elaborating after a stopped elaboration differs from scratch:\n%s", seed, firstDifference(b, a))
		}
	}
	if stopped == 0 {
		t.Error("no elaboration was stopped")
	}
}

// A subtree that fitted in the instance limit where it was may not where it is
// after something before it grew.
func TestIncrementalElaborationRespectsTheInstanceLimit(t *testing.T) {
	leaf := "module leaf; endmodule\n"
	a := func(n int) string {
		return fmt.Sprintf("module a; for (genvar i = 0; i < %d; i++) begin : g leaf l(); end endmodule\n", n)
	}
	b := "module b; leaf x(); leaf y(); endmodule\n"
	top := "module top; a u1(); b u2(); endmodule\n"
	for limit := 5; limit <= 12; limit++ {
		ed := newEditor(map[string]string{"leaf.sv": leaf, "a.sv": a(1), "b.sv": b, "top.sv": top})
		opts := Options{MaxInstances: limit}
		ed.elaborate(opts)
		for _, n := range []int{3, 1, 4} {
			ed.srcs["a.sv"] = a(n)
			inc, ids, scr, sds := ed.elaborate(opts)
			if x, y := Dump(inc, ids), Dump(scr, sds); x != y {
				t.Fatalf("limit %d, a has %d: incremental differs from scratch:\n%s", limit, n, firstDifference(y, x))
			}
		}
	}
}

// A name that leads into another instance (LRM 23.6, 23.8), written where the
// body that holds it is built (a port connection, an override, an array or
// loop bound) or checked, is decided by the rest of the design: narrowing or
// renaming pc in core changes what the bodies of wrap find, though nothing in
// wrap changed, nor in the copy of wrap's body that B takes from A's. An
// instance unrelated to the change is still taken over.
func TestIncrementalElaborationHierarchicalNames(t *testing.T) {
	core := func(decl string) string { return "module core; " + decl + " endmodule\n" }
	edits := []string{core("logic [3:0] pc;"), core("logic [7:0] pq;"), core("logic [7:0] pc;")}
	sub := "module sub(input logic [7:0] x); endmodule\n"
	twice := "module A; wrap w(); endmodule\nmodule B; wrap w(); endmodule\nmodule top; core c(); A a(); B b(); other o(); endmodule\n"
	psub := "module psub #(int W = 1)(); logic [W-1:0] v; logic [7:0] u; assign v = u; endmodule\nmodule leaf; endmodule\n"
	cases := []struct{ name, wrap, top string }{
		{"absolute connection", "module wrap; sub s(.x(top.c.pc)); endmodule\n", ""},
		{"upward connection", "module wrap; sub s(.x(c.pc)); endmodule\n", ""},
		{"connection one level down", "module mid; sub s(.x(top.c.pc)); endmodule\nmodule wrap; mid m(); endmodule\n", ""},
		{"through a generate block", "module wrap; sub s(.x(top.g.c.pc)); endmodule\n",
			"module top; if (1) begin : g core c(); end wrap w(); other o(); endmodule\n"},
		{"override", "module wrap; psub #(.W($bits(top.c.pc))) s(); endmodule\n", ""},
		{"instance array bound", "module wrap; leaf l[$bits(top.c.pc)] (); endmodule\n", ""},
		{"generate loop bound", "module wrap; for (genvar i = 0; i < $bits(top.c.pc); i++) begin : g leaf l(); end endmodule\n", ""},
		{"module with an interface port", "module wrap(bus p); sub s(.x(top.c.pc)); endmodule\n",
			"module top; bus b(); core c(); wrap w(.p(b)); other o(); endmodule\n"},
		{"own parameter, body copied", "module wrap; localparam int P = $bits(top.c.pc); if (P == 8) begin : g leaf l(); end endmodule\n", twice},
		{"parameter default, body copied", "module wrap #(int P = $bits(top.c.pc)); if (P == 8) begin : g leaf l(); end endmodule\n", twice},
		{"hierarchical interface connection", "module bsub(bus p); logic [7:0] q; assign q = p.d; endmodule\nmodule wrap; bsub s(.p(top.c.b)); endmodule\n", ""},
		{"port type in child", "module tsub(input logic [$bits(top.c.pc)-1:0] x); leaf l[$bits(x)] (); endmodule\nmodule wrap; logic [7:0] v; tsub s(.x(v)); endmodule\n", ""},
		{"port default in child", "module tsub(input logic [$bits(top.c.pc)-1:0] x = '0); leaf l[$bits(x)] (); endmodule\nmodule wrap; tsub s(); endmodule\n", ""},
		{"member in child", "module tsub; logic [$bits(top.c.pc)-1:0] y; leaf l[$bits(y)] (); endmodule\nmodule wrap; tsub s(); endmodule\n", ""},
		{"typedef in child", "module tsub; typedef logic [$bits(top.c.pc)-1:0] t; leaf l[$bits(t)] (); endmodule\nmodule wrap; tsub s(); endmodule\n", ""},
		{"connected member", "module wrap; logic [$bits(top.c.pc)-1:0] v; sub s(.x(v)); endmodule\n", ""},
		{"type of a hierarchical name", "module wrap; var type(top.c.pc) v; sub s(.x(v)); endmodule\n", ""},
		{"function", "module wrap; function automatic int f(); return $bits(top.c.pc); endfunction leaf l[f()] (); endmodule\n", ""},
		{"interface member", "interface ifc; logic [$bits(top.c.pc)-1:0] d; endinterface\nmodule wrap; ifc i(); leaf l[$bits(i.d)] (); endmodule\n", ""},
		{"interface port member", "interface ifc; logic [$bits(top.c.pc)-1:0] d; endinterface\nmodule isub(ifc p); leaf l[$bits(p.d)] (); endmodule\nmodule wrap; ifc i(); isub s(.p(i)); endmodule\n", ""},
		{"downward into a member typed upward", "module mid; logic [$bits(top.c.pc)-1:0] d; endmodule\nmodule wrap; mid m(); leaf l[$bits(m.d)] (); endmodule\n", ""},
		{"downward into a port typed upward", "module mid(input logic [$bits(top.c.pc)-1:0] d); endmodule\nmodule wrap; logic [7:0] z; mid m(.d(z)); leaf l[$bits(m.d)] (); endmodule\n", ""},
		{"downward, two levels", "module mid2; logic [$bits(top.c.pc)-1:0] d; endmodule\nmodule mid; mid2 n(); logic [$bits(n.d)-1:0] d; endmodule\nmodule wrap; mid m(); leaf l[$bits(m.d)] (); endmodule\n", ""},
		{"downward through a block that declares the name again", "module xo; logic [$bits(top.c.pc)-1:0] x; endmodule\nmodule ch; logic c; if (1) begin : g xo c(); logic [$bits(c.x)-1:0] d; end endmodule\nmodule wrap; ch c(); leaf l[$bits(c.g.d)] (); endmodule\n", ""},
		{"generate if", "module wrap; if ($bits(top.c.pc) == 8) begin : g leaf l(); end endmodule\n", ""},
		{"generate case", "module wrap; case ($bits(top.c.pc)) 8: begin : g leaf l(); end default: begin : h end endcase endmodule\n", ""},
	}
	for _, tc := range cases {
		for _, check := range []bool{false, true} {
			top := tc.top
			if top == "" {
				top = "module top; core c(); wrap w(); other o(); endmodule\n"
			}
			first, steps := core("logic [7:0] pc;"), edits
			if strings.Contains(tc.wrap, "bsub") {
				first = core("bus #(8) b();")
				steps = []string{core("bus #(4) b();"), core("bus #(8) bb();"), first}
			}
			ed := newEditor(map[string]string{
				"a.sv": first, "b.sv": sub + psub + tc.wrap, "t.sv": top,
				"i.sv": "interface bus #(int W = 8); logic [W-1:0] d; endinterface\n",
				"o.sv": "module other; leaf l(); endmodule\n",
			})
			opts := Options{Tops: []string{"top"}, CheckAssignments: check}
			ed.elaborate(opts)
			for i, src := range steps {
				ed.srcs["a.sv"] = src
				inc, ids, scr, sds := ed.elaborate(opts)
				if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
					t.Errorf("%s (checks %v), edit %d: incremental elaboration differs from scratch:\n%s", tc.name, check, i, firstDifference(b, a))
				}
				if inc.taken == 0 {
					t.Errorf("%s (checks %v), edit %d: other was not taken over", tc.name, check, i)
				}
			}
		}
	}
}

// nodeAt is the node of d at the path, or nil.
func nodeAt(d *Design, path ...string) *Node {
	var at *Node
	for _, t := range d.Tops {
		if t.Name == path[0] {
			at = t
		}
	}
	for _, name := range path[1:] {
		if at == nil {
			return nil
		}
		var next *Node
		for _, c := range at.Children {
			if c.Name == name {
				next = c
			}
		}
		at = next
	}
	return at
}

// A name into an instance the body declares itself, also in a generate block,
// or through it into one that instance declares ("c.d", "c.gg.q", LRM 23.6),
// is decided by the definitions it crosses, which the body notes: editing any
// of them is seen, and editing something else leaves the body to be taken
// over.
func TestIncrementalElaborationDownwardNames(t *testing.T) {
	child := func(body string) string { return "module ch #(parameter int W = 8); " + body + " endmodule\n" }
	grand := func(body string) string { return "interface gi; " + body + " endinterface\n" }
	bodies := []string{
		"module wrap; ch c (); sub s1 (.x(c.d)); sub s2 (.x(c.gg.q)); endmodule\n",
		"module wrap; ch #(.W(8)) c (); psub #(.W($bits(c.d))) p (); leaf l [$bits(c.gg.q)] (); endmodule\n",
		"module wrap #(parameter int P = $bits(c.d)); ch c (); if (P == 8) begin : g leaf l (); end endmodule\n",
		"module wrap; ch c (); for (genvar i = 0; i < $bits(c.gg.q); i++) begin : g leaf l (); end endmodule\n",
		"module wrap; ch c (); for (genvar i = 0; i < 2; i++) begin : g ch c (); sub s (.x(c.d)); sub t (.x(c.gg.q)); end endmodule\n",
	}
	edits := []struct{ file, src string }{
		{"c.sv", child("logic [W/2-1:0] d; gi gg ();")},
		{"c.sv", child("logic [W-1:0] dd; gi gg ();")},
		{"c.sv", ""},
		{"c.sv", "interface ch; logic [3:0] d; gi gg (); endinterface\n"},
		{"c.sv", "module ch #(parameter int W = 4); logic [W-1:0] d; gi gg (); endmodule\n"},
		{"c.sv", child("logic [W-1:0] d; gj gg ();")},
		{"c.sv", child("logic [W-1:0] d; gi gg ();")},
		{"g.sv", grand("logic [3:0] q;")},
		{"g.sv", grand("logic [7:0] qq;")},
		{"g.sv", ""},
		{"g.sv", grand("logic [7:0] q;")},
		{"o.sv", "module other; leaf l (); logic zz; endmodule\n"},
	}
	for bi, body := range bodies {
		for _, check := range []bool{false, true} {
			ed := newEditor(map[string]string{
				"c.sv": child("logic [W-1:0] d; gi gg ();"),
				"g.sv": grand("logic [7:0] q;"),
				"j.sv": "interface gj; logic [1:0] q; endinterface\n",
				"s.sv": "module sub (input logic [7:0] x); endmodule\nmodule psub #(parameter int W = 1) (); logic [W-1:0] v; logic [7:0] u; assign v = u; endmodule\nmodule leaf; endmodule\n",
				"w.sv": body,
				"o.sv": "module other; leaf l (); endmodule\n",
				"t.sv": "module top; wrap w (); other o (); endmodule\n",
			})
			opts := Options{Tops: []string{"top"}, CheckAssignments: check}
			prev, _, _, _ := ed.elaborate(opts)
			for i, ch := range edits {
				before := nodeAt(prev, "top", "w", "c")
				ed.srcs[ch.file] = ch.src
				inc, ids, scr, sds := ed.elaborate(opts)
				if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
					t.Errorf("body %d (checks %v), edit %d: incremental elaboration differs from scratch:\n%s", bi, check, i, firstDifference(b, a))
				}
				if ch.file == "o.sv" && (before == nil || nodeAt(inc, "top", "w", "c") != before) {
					t.Errorf("body %d (checks %v): wrap was not taken over after an edit of other", bi, check)
				}
				prev = inc
			}
		}
	}
}

// Random edits of a design that names things in other instances in each of
// the ways a body can (downward, through its own name or its definition's,
// through a generate block, one not built, or an array element, upward, from
// the top, into a child whose member or port is typed through another
// instance), each elaboration taking what the last found, match elaborating
// from nothing.
func TestIncrementalElaborationHierarchicalNamesRandom(t *testing.T) {
	names := []string{"c.d", "c.gg.q", "wrap.c.d", "w.c.d", "top.w.c.d", "top.k.d", "k.d", "g.c2.d", "h.c3.d", "ca[0].d", "cb.d", "m.d", "m.m2.d"}
	files := map[string][]string{
		"c.sv": {
			"module ch #(parameter int W = 8); logic [W-1:0] d; gi gg (); endmodule\n",
			"module ch #(parameter int W = 4); logic [W-1:0] d; gi gg (); endmodule\n",
			"module ch #(parameter int W = 8); logic [W-1:0] dd; gi gg (); endmodule\n",
			"interface ch; logic [3:0] d; gi gg (); endinterface\n",
			"",
		},
		"g.sv": {"interface gi; logic [7:0] q; endinterface\n", "interface gi; logic [3:0] q; endinterface\n", ""},
		"k.sv": {"module kk; logic [7:0] d; endmodule\n", "module kk; logic [3:0] d; endmodule\n", "module kk; endmodule\n"},
		"t.sv": {
			"module top; kk k (); wrap w (); other o (); endmodule\n",
			"module top; kk k (); wrap w (); other o (); logic zz; endmodule\n",
			"module top; wrap w (); other o (); endmodule\n",
		},
		"o.sv": {"module other; leaf l (); endmodule\n", "module other; leaf l (); logic zz; endmodule\n"},
		"m.sv": {
			"module mid; logic [$bits(top.k.d)-1:0] d; ch m2 (); endmodule\n",
			"module mid; logic [7:0] d; ch m2 (); endmodule\n",
			"module mid (input logic [$bits(top.k.d)-1:0] pd); logic [$bits(pd)-1:0] d; ch m2 (); endmodule\n",
			"module mid; ch m2 (); logic [$bits(m2.d)-1:0] d; endmodule\n",
			"module mid; ch m2 (); logic [$bits(m2.gg.q)-1:0] d; endmodule\n",
			"module mx; logic [$bits(top.k.d)-1:0] d; endmodule\nmodule mid; logic gm; if (1) begin : g mx gm (); logic [$bits(gm.d)-1:0] e; end ch m2 (); logic [7:0] d; endmodule\n",
			"module mid; logic gm; if (1) begin : g kk gm (); logic [$bits(gm.d)-1:0] e; end ch m2 (); logic [$bits(g.e)-1:0] d; endmodule\n",
			"module mid; typedef struct packed { logic [1:0] d; } st; ch m2 (); function automatic int f(); st m2; return $bits(m2.d); endfunction logic [f()-1:0] d; endmodule\n",
		},
		"u.sv": {
			"module tsub (input logic [$bits(top.k.d)-1:0] x); leaf l [$bits(x)] (); endmodule\n",
			"module tsub (input logic [7:0] x); leaf l [$bits(x)] (); endmodule\n",
			"module tsub (input logic [$bits(top.k.d)-1:0] x = '0); leaf l [$bits(x)] (); endmodule\n",
			"module tsub; logic [$bits(top.k.d)-1:0] y; leaf l [$bits(y)] (); endmodule\n",
		},
	}
	for seed := int64(0); seed < 40; seed++ {
		rng := rand.New(rand.NewSource(seed))
		var body strings.Builder
		body.WriteString("module wrap; ch c (); ch ca [2] (); ch cb (); if (1) begin : g ch c2 (); end if (0) begin : h kk c3 (); end\n")
		body.WriteString("  mid m (); dn dd (); tsub t ();\n")
		for i := range 3 {
			fmt.Fprintf(&body, "  sub s%d (.x(%s));\n", i, names[rng.Intn(len(names))])
		}
		fmt.Fprintf(&body, "  psub #(.W($bits(%s))) p ();\nendmodule\n", names[rng.Intn(len(names))])
		srcs := map[string]string{
			"s.sv": "module sub (input logic [7:0] x); endmodule\nmodule psub #(parameter int W = 1) (); logic [W-1:0] v; logic [7:0] u; assign v = u; endmodule\nmodule leaf; endmodule\n" +
				"module dn; mid m (); leaf lm [$bits(m.d)] (); leaf lq [$bits(m.m2.d)] (); leaf lg [$bits(m.g.e)] (); endmodule\n",
			"w.sv": body.String(),
		}
		for f, vs := range files {
			srcs[f] = vs[0]
		}
		ed := newEditor(srcs)
		opts := Options{Tops: []string{"top"}, CheckAssignments: seed%2 == 0}
		for step := 0; step < 10; step++ {
			inc, ids, scr, sds := ed.elaborate(opts)
			if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
				t.Fatalf("seed %d step %d: incremental elaboration differs from scratch:\n%s\n%s", seed, step, ed.srcs["w.sv"], firstDifference(b, a))
			}
			keys := make([]string, 0, len(files))
			for f := range files {
				keys = append(keys, f)
			}
			sort.Strings(keys)
			f := keys[rng.Intn(len(keys))]
			ed.srcs[f] = files[f][rng.Intn(len(files[f]))]
		}
	}
}

// A directive written in a module counts only while the module has an instance, so
// an edit elsewhere that adds or removes the only one decides what is bound (LRM
// 23.11), and what is kept from the last elaboration must follow.
func TestIncrementalElaborationBindInAModule(t *testing.T) {
	for _, holder := range []string{
		"module n; bind leaf chk c(); endmodule\n",
		"module n; bind top.a chk c(); bind nope chk d(); endmodule\n",
		"module n; bind top w q(); endmodule\nmodule w; bind leaf chk c(); endmodule\n",
		"interface n; bind leaf : top.a, $root.top.g.b chk c(), d(); endinterface\n",
	} {
		ed := newEditor(map[string]string{
			"chk.sv": "module chk; logic [3:0] x; wire y = x[0:3]; endmodule\n", "leaf.sv": "module leaf #(int P = 1); logic [P:0] v; string s; assign s = v; endmodule\n",
			"n.sv": holder, "top.sv": "",
		})
		counts := map[int]bool{}
		for step, inst := range []string{"", "n u();", "", "if (0) n u();", "n u();", "n u(); n w();", "if (1) begin : h n u(); end", ""} {
			ed.srcs["top.sv"] = "module top; leaf a(); if (1) begin : g leaf #(2) b(); end " + inst + " endmodule\n"
			inc, ids, scr, sds := ed.elaborate(Options{CheckAssignments: true, Tops: []string{"top"}})
			if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
				t.Fatalf("%q step %d: not what elaborating from nothing gives:\n%s", holder, step, firstDifference(b, a))
			}
			counts[scr.Count] = true
		}
		if len(counts) < 3 {
			t.Errorf("%q: the edits changed too little: %v", holder, counts)
		}
	}
}
