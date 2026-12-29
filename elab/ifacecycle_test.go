package elab

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

// An interface instance connected to its own port, however the connection is
// written, is one error at the connection, and not a stack overflow, which no
// caller can recover from. The error has a clause if the connection is the name
// alone, and is a limit of this tool otherwise.
func TestInterfaceConnectedToItself(t *testing.T) {
	const (
		bus  = "interface bus #(parameter int W = 1) (bus p); logic [W-1:0] v; modport mp(input v); endinterface\n"
		any1 = "interface bus #(parameter int W = 1) (interface p); logic [W-1:0] v; endinterface\n"
		any2 = "interface bus (interface p [2]); logic v; endinterface\n"
	)
	for _, c := range []struct{ name, src, at string }{
		{"positional", bus + "module A; bus s(s); endmodule", "s); end"},
		{"named", bus + "module A; bus s(.p(s)); endmodule", "s)); end"},
		{"parentheses", bus + "module A; bus s((s)); endmodule", "(s)); end"},
		{"implicit name", "interface bus(bus s); endinterface\nmodule A; bus s(.s); endmodule", "s); end"},
		{"wildcard", "interface bus(bus s); endinterface\nmodule A; bus s(.*); endmodule", "s(.*)"},
		{"generic port", any1 + "module A; bus s(s); endmodule", "s); end"},
		{"no implicit nets", "`default_nettype none\n" + bus + "module A; bus s(s); endmodule", "s); end"},
		{"modport", bus + "module A; bus s(s.mp); endmodule", "s.mp"},
		{"own port", bus + "module A; bus s(s.p); endmodule", "s.p"},
		{"other modport", "interface bus(bus.a p); logic x; modport a(input x); modport b(input x); endinterface\nmodule A; bus s(s.b); endmodule", "s.b"},
		{"array split", bus + "module A; bus s [2] (s); endmodule", "s); end"},
		{"array of one", bus + "module A; bus s [1] (s[0]); endmodule", "s[0]"},
		{"first element", bus + "module A; bus s [3] (s[0]); endmodule", "s[0]"},
		{"last element", bus + "module A; bus s [3] (s[2]); endmodule", "s[2]"},
		{"array split in two dimensions", bus + "module A; bus s [2][2] (s); endmodule", "s); end"},
		{"array port", any2 + "module A; bus s [2] (s); endmodule", "s); end"},
		{"array port slice", any2 + "module A; bus s [3] (s[1:2]); endmodule", "s[1:2]"},
		{"generate block", bus + "module A; if (1) begin : g bus s(s); end endmodule", "s); end"},
		{"generate loop", bus + "module A; for (genvar i = 0; i < 3; i++) begin : g bus s(s); end endmodule", "s); end"},
		{"net after the block", bus + "module A; if (1) begin : g bus s(s); end wire s; endmodule", "s); end"},
		{"bind", bus + "module A; endmodule\nbind A bus s(s);", "s);"},
		{"parameters", bus + "module A; bus #(3) s(s); wire [2:0] w = s.v; defparam s.W = 3; endmodule", "s); wire"},
		{"parameter through the port", bus + "module A; bus #(3) s(s); localparam int N = s.W; endmodule", "s); local"},
		{"used below", any1 + "module B(interface q); bus r(q); wire w = r.v; endmodule\nmodule A; bus s(s); B b(s); B c(s); endmodule", "s); B b"},
		{"passed on inside", "interface in(interface q); endinterface\ninterface bus(interface p); in i(p); if (1) begin : g in j(p); end endinterface\nmodule A; bus s(s); endmodule", "s); end"},
		{"beside a good port", "interface leaf; endinterface\ninterface bus(interface p, interface q); endinterface\nmodule A; leaf l(); bus s(l, s); endmodule", "s); end"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, opts := range []Options{{}, {CheckAssignments: true}, {DisableSharing: true, CheckAssignments: true}} {
				_, all := elaborate(t, c.src, opts)
				var ds []diag.Diagnostic
				for _, d := range all {
					if d.Severity == diag.Error {
						ds = append(ds, d)
					}
				}
				if len(ds) != 1 {
					t.Fatalf("want one error, got %v", all)
				}
				d := ds[0]
				message, clause := `is connected to its own instance "s"`, "23.3.3.4"
				switch {
				case strings.ContainsAny(c.at[:2], ".["): // a modport, a port or an element
					message, clause = message+", which is not supported", ""
				case strings.Contains(c.src, "(.s)") || strings.Contains(c.src, "(.*)"):
					clause = "23.3.2.3"
				}
				if d.Code != diag.CodeInterfacePortMismatch || d.Clause != clause || !strings.HasSuffix(d.Message, message) {
					t.Errorf("%+v", d)
				}
				at := strings.LastIndex(c.src, c.at)
				line := strings.Count(c.src[:at], "\n")
				col := at - (strings.LastIndex(c.src[:at], "\n") + 1)
				if int(d.Range.Line) != line || int(d.Range.Character) != col {
					t.Errorf("reported at %d:%d, want %d:%d", d.Range.Line, d.Range.Character, line, col)
				}
			}
		})
	}
}

// In a block, a connection of an instance to its own name is to the first
// declaration of that name around it, whatever that is (LRM 6.10, 23.9): what
// is wrong with that one is reported, and not a connection to itself.
func TestInterfaceNamedAsWhatIsAroundIt(t *testing.T) {
	const pre = "interface leaf; logic v; endinterface\ninterface hop(interface p); logic v; endinterface\n"
	const nothing, notOne = "which nothing connects", `"s" is not an interface instance`
	inner := "if (1) begin : g hop s(s); end "
	for _, c := range []struct{ name, src, want string }{
		{"port of a top", "module sub(interface s); " + inner + "endmodule", nothing},
		{"array port of a top", "module sub(interface s[2]); if (1) begin : g hop s[2](s); end endmodule", nothing},
		{"port of a top in a loop", "module sub(leaf s); for (genvar i = 0; i < 2; i++) begin : g hop s(s); end endmodule", nothing},
		{"failed port", "module sub(interface s); " + inner + "endmodule\nmodule top; sub u(nothere); endmodule", `"nothere" is not an interface instance`},
		{"failed array port", "module sub(interface s[2]); if (1) begin : g hop s[2](s); end endmodule\nmodule top; sub u(nothere); endmodule", `"nothere" is not an array of interface instances`},
		{"port left open", "module sub(interface s); " + inner + "hop t(s); endmodule\nmodule top; sub u(); endmodule", `interface port "s" of "sub" is not connected`},
		{"connected port", "module sub(interface s); " + inner + "endmodule\nmodule top; leaf l(); sub u(l); endmodule", ""},
		{"connected array port", "module sub(interface s[2]); if (1) begin : g hop s[2](s); end endmodule\nmodule top; leaf l[2](); sub u(l); endmodule", ""},
		{"connected port in a loop", "module sub(leaf s); for (genvar i = 0; i < 2; i++) begin : g hop s(s); end endmodule\nmodule top; leaf l(); sub u(l); endmodule", ""},
		{"net", "module A; wire s; " + inner + "endmodule", notOne},
		{"module instance", "module M; endmodule\nmodule A; M s(); " + inner + "endmodule", notOne},
		{"imported variable", "package p; int s; endpackage\nmodule A; import p::s; " + inner + "endmodule", notOne},
		{"the block", "module A; if (1) begin : s hop s(s); end endmodule", notOne},
		{"variable before an interface", "module A; leaf s(); if (1) begin : g logic s; if (1) begin : h hop s(s); end end endmodule", notOne},
		{"variable below", "module A; leaf s(); if (1) begin : g if (1) begin : h hop s(s); end logic s; end endmodule", ""},
		{"another name behind a variable", "module A; leaf s(); if (1) begin : g logic s; hop h(s); end endmodule", notOne},
		{"array behind a variable", "module A; leaf s[2](); if (1) begin : g logic s; hop h[2](s); hop k(s[0]); end endmodule", "is not an interface instance"},
		{"bind above the module", "bind A hop x(s);\nmodule A; leaf s(); endmodule", ""},
	} {
		_, ds := elaborate(t, pre+c.src, Options{CheckAssignments: true})
		if c.want == "" {
			if len(ds) != 0 {
				t.Errorf("%s: %v", c.name, ds)
			}
			continue
		}
		if len(ds) == 0 {
			t.Errorf("%s: accepted", c.name)
		}
		for _, d := range ds {
			if !strings.Contains(d.Message, c.want) {
				t.Errorf("%s: %v", c.name, d)
			}
		}
		if len(ds) > 1 && c.name != "array behind a variable" {
			t.Errorf("%s: want one error, got %v", c.name, ds)
		}
	}
	// What an instance of an undefined module is cannot be known, so only the
	// module is reported.
	for _, src := range []string{
		"module A; nomod s(); " + inner + "endmodule",
		"module A; leaf s(); if (1) begin : g nomod s(); hop u(s); end endmodule",
		"module A; nomod s[2](); hop u(s[0]); hop v(s[1].mp); hop w[2](s); endmodule",
		"module A; nomod s(); hop u(s.i.mp); endmodule",
		"interface two(interface p[2]); endinterface\nmodule A; nomod s[2](); two u(s); two v(s[0:1]); hop w(s[0]); endmodule",
		"module B(interface s); " + inner + "endmodule\nmodule A; nomod s(); B b(s); B c(.s); B d(.*); endmodule",
	} {
		for _, opts := range []Options{{CheckAssignments: true}, {CheckAssignments: true, KeepUnresolved: true}} {
			if _, ds := elaborate(t, pre+src, opts); len(ds) != 1 || ds[0].Code != diag.CodeUnknownModule {
				t.Errorf("undefined module: %s: %v", src, ds)
			}
		}
	}
	for _, src := range []string{
		"module M; endmodule\nmodule A; leaf s(); if (1) begin : g M s(); hop u(s); end endmodule",
		"module A; module M; endmodule M s(); hop u(s); endmodule",
	} {
		_, ds := elaborate(t, pre+src, Options{CheckAssignments: true})
		if !slices.ContainsFunc(ds, func(d diag.Diagnostic) bool { return d.Message == notOne }) {
			t.Errorf("%s: %v", src, ds)
		}
	}
}

// A longer cycle cannot be written with names: one of its connections is to an
// instance further down, which is not declared there (LRM 6.10). That one is
// the error, and those that follow it back are not.
func TestLongerInterfaceCyclesEnd(t *testing.T) {
	const bus = "interface bus(interface p); logic v; endinterface\n"
	for _, c := range []struct {
		name, src string
		errors    int
	}{
		{"two", bus + "module A; bus a(b); bus b(a); endmodule", 1},
		{"three", bus + "module A; bus a(c); bus b(a); bus c(b); endmodule", 1},
		{"through a module", bus + "module B(interface q); bus r(q); endmodule\nmodule A; bus s(b.r); B b(s); endmodule", 1},
		{"module to itself", bus + "module B(interface q); bus r(q); endmodule\nmodule A; B b(b.r); endmodule", 1},
		{"across a loop", bus + "module A; for (genvar i = 0; i < 2; i++) begin : g bus s(g[1-i].s); end endmodule", 1},
		{"hierarchical", bus + "module A; bus s(A.s); endmodule", 1},
		{"from the root", bus + "module A; bus s($root.A.s); endmodule", 1},
		{"upward", bus + "module B; bus s(A.t); endmodule\nmodule A; bus t(b.s); B b(); endmodule", 2},
		{"bound into itself", "interface leaf; endinterface\n" + bus + "module A; leaf l(); bus s(l); endmodule\nbind bus bus x(x);", 2}, // the other is LRM 23.11: x is a bus too
		{"instantiates itself", "interface bus; bus x(); endinterface\nmodule A; bus s(); endmodule", 1},
	} {
		for _, opts := range []Options{{}, {CheckAssignments: true}} {
			if _, ds := elaborate(t, c.src, opts); len(ds) != c.errors {
				t.Errorf("%s: want %d errors, got %v", c.name, c.errors, ds)
			}
		}
	}
}

// Interface instances connected to others, in chains and by several ways to
// one instance, are legal (LRM 23.3.3.4), as is a name that is also the
// instance's own but was declared before it in a scope around it (LRM 6.10).
func TestInterfaceChainsAreLegal(t *testing.T) {
	d := mustElab(t, `
interface leaf #(parameter int W = 1) (); logic [W-1:0] v; endinterface
interface hop(interface p); localparam int W = p.W; logic [W-1:0] v; modport mp(input v); endinterface
interface two(interface p, interface q); localparam int W = p.W + q.W; endinterface
interface many(interface p [2]); localparam int W = p[0].W; endinterface
interface same(interface s); localparam int W = s.W; endinterface
module sink(interface q); wire w = q.p.p.p.v; endmodule
module pass(interface q); hop r(q); hop s(r); two t(q, s); endmodule
module top;
  leaf #(5) a ();
  hop b (a); hop c (b.mp); hop d (c); sink u (d);
  two e (a, a); two f (e, e); two g (f, e);
  leaf #(6) arr [2] ();
  hop h [2] (arr); hop i [2] (h[1]); many j (h);
  pass k (d); pass l (g);
  leaf #(7) s ();
  leaf #(8) m [2] ();
  if (1) begin : blk
    hop s (s);
    hop m [2] (m);
    if (1) begin : in hop s (.p(s)); end
  end
  for (genvar n = 0; n < 2; n++) begin : loop hop m (m[n]); same s (.s); end
  if (1) begin : wild same s (.*); end
endmodule`, Options{CheckAssignments: true})
	for path, want := range map[string]int{
		"f.W": 20, "g.W": 30, "h[1].W": 6, "i[0].W": 6, "j.W": 6, "k.t.W": 10, "l.t.W": 60,
		"blk.s.W": 7, "blk.m[1].W": 8, "blk.in.s.W": 7, "loop[1].m.W": 8, "loop[0].s.W": 7, "wild.s.W": 7,
	} {
		cut := strings.LastIndex(path, ".")
		if got := paramStr(d.Find("top."+path[:cut]), path[cut+1:]); got != fmt.Sprintf("32'sh%08x", want) {
			t.Errorf("%s = %s, want %d", path, got, want)
		}
	}
}

// ifaceChain is a design of n interface instances, each with every port
// connected to the one before it: a chain, or with two ports a graph with a way
// to the first instance for every subset of the others. Each has a generate
// block, whose key holds what its instance is connected to as well.
func ifaceChain(n, ports, firstWidth int) string {
	var sb strings.Builder
	names, conns := []string{"interface p0"}, "%[1]s"
	for i := 1; i < ports; i++ {
		names, conns = append(names, fmt.Sprintf("interface p%d", i)), conns+", %[1]s"
	}
	fmt.Fprintf(&sb, "interface leaf #(parameter int W = 1) (); logic [W-1:0] v; endinterface\n")
	fmt.Fprintf(&sb, "interface hop (%s); logic v; if (1) begin : g logic w; assign w = v; end endinterface\n", strings.Join(names, ", "))
	fmt.Fprintf(&sb, "module sink (interface q); if (1) begin : g wire w = q.v; end endmodule\nmodule top;\n  leaf #(%d) i0 ();\n", firstWidth)
	for i := 1; i < n; i++ {
		fmt.Fprintf(&sb, "  hop i%d (%s);\n", i, fmt.Sprintf(conns, fmt.Sprintf("i%d", i-1)))
	}
	fmt.Fprintf(&sb, "  sink u (i%d);\nendmodule\n", n-1)
	return sb.String()
}

// The key of a module is as long however many instances it reaches, and what it
// takes to work it out follows their number: written out, that of a graph
// doubles with each instance, and so does that of a chain of instances with a
// generate block.
func TestSpecializationKeysOfLongChains(t *testing.T) {
	for _, ports := range []int{1, 2} {
		var size int
		for _, n := range []int{10, 300} {
			d := mustElab(t, ifaceChain(n, ports, 1), Options{CheckAssignments: true})
			u := d.Find("top.u")
			var one Keyer
			key := one.Key(u)
			if key == "" {
				t.Fatal("no key")
			}
			// Every instance once, and the generate block in each but the first.
			if want := 2*n - 1; one.worked != want {
				t.Errorf("%d ports, %d instances: %d digests, want %d", ports, n, one.worked, want)
			}
			var all Keyer
			d.Walk(func(n *Node) bool {
				if k := all.Key(n); k == "" || k != n.SpecializationKey() {
					t.Errorf("%s: a Keyer for all nodes gives another key", n.Path())
				}
				return true
			})
			if all.worked != one.worked {
				t.Errorf("%d digests for every node, %d for the last", all.worked, one.worked)
			}
			if size == 0 {
				size = len(key)
			}
			if len(key) != size {
				t.Errorf("%d ports, %d instances: a key of %d bytes, want %d", ports, n, len(key), size)
			}
		}
	}
}

// Keys are equal for what looks alike and differ for what does not, however
// far away the difference is.
func TestSpecializationKeysThroughChains(t *testing.T) {
	const n = 40
	d := mustElab(t, `
interface leaf #(parameter int W = 1) (); logic [W-1:0] v; endinterface
interface hop (interface p); endinterface
interface two (interface p, interface q); endinterface
interface holds #(parameter int W = 1) (); leaf #(W) i (); endinterface
module sink (interface q); endmodule
module chain #(parameter int W = 1) ();
  leaf #(W) l ();
  hop h0 (l); hop h1 (h0); hop h2 (h1); hop h3 (h2);
  sink u (h3); sink v (h2);
endmodule
module top;
  chain #(1) a (); chain #(1) b (); chain #(2) c ();
  leaf #(1) x (); leaf #(1) x2 (); leaf #(2) y ();
  two xx (x, x); two xx2 (x, x2); two xy (x, y); two yx (y, x);
  sink sxx (xx); sink sxx2 (xx2); sink sxy (xy); sink syx (yx);
  holds #(1) h1 (); holds #(1) h2 (); holds #(1) h3 ();
  defparam h3.i.W = 9;
  hop p1 (h1); hop p2 (h2); hop p3 (h3);
  sink s1 (p1); sink s2 (p2); sink s3 (p3);
endmodule`, Options{Tops: []string{"top"}})
	key := func(p string) string { return d.Find("top." + p).SpecializationKey() }
	for _, c := range []struct {
		a, b string
		same bool
	}{
		{"a.u", "b.u", true}, {"a.u", "c.u", false}, {"a.u", "a.v", false},
		{"sxx", "sxx2", true}, {"sxx", "sxy", false}, {"sxy", "syx", false},
		{"s1", "s2", true}, {"s1", "s3", false},
	} {
		if got := key(c.a) == key(c.b); got != c.same {
			t.Errorf("%s and %s: same key %v, want %v", c.a, c.b, got, c.same)
		}
	}
	// The far end of a chain.
	d1, d2 := mustElab(t, ifaceChain(n, 2, 1), Options{}), mustElab(t, ifaceChain(n, 2, 2), Options{})
	if d1.Find("top.u").SpecializationKey() == d2.Find("top.u").SpecializationKey() {
		t.Error("two designs share a key")
	}
}

// Should a cycle ever reach the keys, the nodes that lead into it have none and
// the others keep theirs; and a chain as long as the instance limit does not
// use the stack.
func TestKeyerEndsOnACycle(t *testing.T) {
	d := mustElab(t, `
interface leaf (); endinterface
interface hop (interface p); endinterface
module sink (interface q); endmodule
module top; leaf l (); hop a (l); hop b (a); hop c (b); sink u (c); sink v (a); sink w (l); endmodule`, Options{})
	at := func(p string) *Node { return d.Find("top." + p) }
	at("a").Ports[0].Interface = at("b")
	var k Keyer
	for _, p := range []string{"u", "v", "a", "b", "c"} {
		if k.Key(at(p)) != "" || at(p).SpecializationKey() != "" {
			t.Errorf("%s has a key", p)
		}
	}
	if k.Key(at("w")) == "" {
		t.Error("w has no key")
	}

	first := at("l")
	prev := first
	for i := 0; i < 1_000_000; i++ {
		n := &Node{Kind: KindInstance, Def: first.Def, Scope: first.Scope, Env: first.Env, Ports: []PortBinding{{Interface: prev}}}
		prev = n
	}
	if prev.SpecializationKey() == "" {
		t.Error("the last instance of a long chain has no key")
	}
}

// A cycle that appears and disappears between edits leaves nothing behind:
// each design is the one elaborating from nothing gives.
func TestIncrementalInterfaceCycle(t *testing.T) {
	const (
		good  = "module mid(interface q); hop s (q); hop r (s); sink u (r); endmodule\n"
		self  = "module mid(interface q); hop s (s); hop r (s); sink u (r); endmodule\n"
		two   = "module mid(interface q); hop s (r); hop r (s); sink u (r); endmodule\n"
		array = "module mid(interface q); hop s [2] (s[1]); hop r (s[0]); sink u (r); endmodule\n"
	)
	for _, check := range []bool{false, true} {
		ed := newEditor(map[string]string{
			"leaf.sv": "interface leaf #(parameter int W = 4) (); logic [W-1:0] v; endinterface\n",
			"hop.sv":  "interface hop (interface p); logic [3:0] v; if (1) begin : g wire [3:0] w = p.v; end endinterface\n",
			"sink.sv": "module sink (interface q); wire [3:0] w; assign w = q.v[0 +: 4]; endmodule\n",
			"mid.sv":  good,
			"in.sv":   "module inner; endmodule\nmodule outer; inner i (); leaf l (); hop h (l); endmodule\n",
			"top.sv":  "module top; leaf l (); hop h (l); mid a (l); mid b (h); sink z (h); outer o (); endmodule\n",
		})
		taken := 0
		for step, edit := range []struct {
			file, text string
			errors     int
		}{
			{"mid.sv", good, 0}, {"mid.sv", self, 1}, {"mid.sv", self + "\n", 1}, {"mid.sv", good, 0},
			{"mid.sv", two, 1}, {"mid.sv", array, 1}, {"mid.sv", good, 0},
			{"top.sv", "module top; leaf l (); hop h (h); mid a (l); mid b (h); sink z (h); outer o (); endmodule\n", 1},
			{"top.sv", "module top; leaf l (); hop h (l); mid a (l); mid b (h); sink z (h); outer o (); endmodule\n", 0},
			{"leaf.sv", "interface leaf #(parameter int W = 4) (); logic [W-1:0] v; logic x; endinterface\n", 0},
		} {
			ed.srcs[edit.file] = edit.text
			inc, ids, scr, sds := ed.elaborate(Options{CheckAssignments: check})
			if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
				t.Fatalf("step %d: incremental elaboration differs from scratch:\n%s", step, firstDifference(b, a))
			}
			if len(ids) != edit.errors {
				t.Errorf("step %d: want %d errors, got %v", step, edit.errors, ids)
			}
			checkKeys(t, fmt.Sprintf("step %d", step), inc)
			taken += inc.taken
		}
		if taken == 0 {
			t.Error("nothing was taken over")
		}
	}
}
