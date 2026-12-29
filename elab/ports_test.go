package elab

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

func codesOf(ds []diag.Diagnostic) string {
	var out []string
	for _, d := range ds {
		out = append(out, d.Code)
	}
	return strings.Join(out, ",")
}

// mustElabLenient elaborates and fails on errors, tolerating warnings (the
// width mismatches some connections here have on purpose).
func mustElabLenient(t testing.TB, src string) *Design {
	t.Helper()
	d, ds := elaborate(t, src, Options{})
	for _, x := range ds {
		if x.Severity == diag.Error {
			t.Fatalf("diagnostics: %v", ds)
		}
	}
	return d
}

func portOf(n *Node, name string) *PortBinding {
	for i := range n.Ports {
		if n.Ports[i].Name == name {
			return &n.Ports[i]
		}
	}
	return nil
}

func exprText(b *PortBinding) string {
	if b == nil || b.Expr == nil {
		return "-"
	}
	return ast.ExprString(b.Expr)
}

func TestPortConnectionForms(t *testing.T) {
	d := mustElabLenient(t, `module top;
  logic [7:0] a, b, q; logic clk;
  wire [3:0] n;
  leaf pos(clk, a, q);
  leaf named(.clk(clk), .d(b), .q(q));
  leaf sparse(.clk(clk), .d(), .q());
  leaf short(clk);
  leaf imp(.clk, .d(a), .q);
  leaf wild(.*, .d());
  leaf mixed_wild(.*, .d(b), .q());
  leaf bits(.clk(clk), .d(a[3:0]), .q(n));
  leaf cat(.clk(clk), .d({a[3:0], b[3:0]}), .q({n, n}));
endmodule
module leaf(input clk, input [7:0] d, output [7:0] q); endmodule`)
	want := map[string]string{
		"top.pos":        "clk:pos:clk,d:pos:a,q:pos:q",
		"top.named":      "clk:named:clk,d:named:b,q:named:q",
		"top.sparse":     "clk:named:clk,d:none:-,q:none:-",
		"top.short":      "clk:pos:clk,d:none:-,q:none:-",
		"top.imp":        "clk:implicit:clk,d:named:a,q:implicit:q",
		"top.wild":       "clk:wildcard:clk,d:none:-,q:wildcard:q",
		"top.mixed_wild": "clk:wildcard:clk,d:named:b,q:none:-",
	}
	kinds := map[ConnKind]string{ConnNone: "none", ConnPositional: "pos", ConnNamed: "named", ConnImplicit: "implicit", ConnWildcard: "wildcard"}
	for path, w := range want {
		var got []string
		for _, b := range d.Find(path).Ports {
			got = append(got, b.Name+":"+kinds[b.Kind]+":"+exprText(&b))
		}
		if strings.Join(got, ",") != w {
			t.Errorf("%s:\n got %s\nwant %s", path, strings.Join(got, ","), w)
		}
	}
	// Types are resolved on both sides.
	b := portOf(d.Find("top.pos"), "d")
	if b.PortType.String() != "logic [7:0]" || b.ExprType.String() != "logic [7:0]" || b.Direction != ast.DirInput {
		t.Errorf("types: %v %v %v", b.PortType, b.ExprType, b.Direction)
	}
	if q := portOf(d.Find("top.pos"), "q"); q.Direction != ast.DirOutput {
		t.Errorf("q direction %v", q.Direction)
	}
}

func TestPortWidthsFollowTheInstance(t *testing.T) {
	// The port's width depends on the instance's parameter: each instance is
	// checked against its own.
	c := compile(t, map[string]string{"t.sv": `module top;
  logic [7:0] a8; logic [15:0] a16;
  leaf #(.W(8)) ok8(.d(a8));
  leaf #(.W(16)) ok16(.d(a16));
  leaf #(.W(8)) bad(.d(a16));
endmodule
module leaf #(parameter W = 4) (input [W-1:0] d); endmodule`})
	d, ds := Elaborate(nil, c, Options{})
	if len(ds) != 1 || ds[0].Code != diag.CodePortWidthMismatch || ds[0].Severity != diag.Warning {
		t.Fatalf("diagnostics: %v", ds)
	}
	if w := portOf(d.Find("top.ok16"), "d").PortType.String(); w != "logic [15:0]" {
		t.Errorf("ok16 port type = %s", w)
	}
	if w := portOf(d.Find("top.bad"), "d").PortType.String(); w != "logic [7:0]" {
		t.Errorf("bad port type = %s", w)
	}
}

func TestPortConnectionErrors(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"unknown port", "leaf u(.nope(a));", diag.CodeUnknownPort},
		{"too many", "leaf u(a, a, a);", diag.CodeTooManyPorts},
		{"duplicate", "leaf u(.d(a), .d(a));", diag.CodeDuplicatePortConnection},
		{"mixed", "leaf u(a, .q(a));", diag.CodeMixedPortConnections},
		{"output to an expression", "leaf u(.d(a), .q(a + 1));", diag.CodeInvalidOutputConnection},
		{"output to a literal", "leaf u(.d(a), .q(8'h0));", diag.CodeInvalidOutputConnection},
		{"inout to an expression", "wide u(.p(a + 1));", diag.CodeInvalidInoutConnection},
		{"input from a string", `leaf u(.d("str"), .q(a));`, diag.CodePortWidthMismatch},
		{"input from a real", "leaf u(.d(1.5), .q(a));", ""},
		{"undeclared select", "leaf u(.d(nosuch[0] + 1));", diag.CodeUndeclared},
		{"implicit operand", "leaf u(.d(nosuch + 1));", ""},
		{"width warning", "leaf u(.d(w16), .q(a));", diag.CodePortWidthMismatch},
		{"output width warning", "leaf u(.d(a), .q(w16));", diag.CodePortWidthMismatch},
		{"fine", "leaf u(.d(a), .q(a));", ""},
		{"unsized fill literal", "leaf u(.d('0), .q(a));", ""},
		{"parenthesised fill literal", "leaf u(.d(('1)), .q(a));", ""},
		{"sized zero is still checked", "leaf u(.d(1'b0), .q(a));", diag.CodePortWidthMismatch},
		{"inout to a net", "wire [15:0] n16; wide u(.p(n16));", ""},
		{"inout to a variable", "wide u(.p(w16));", diag.CodeInvalidInoutConnection},
	}
	for _, c := range cases {
		src := `module top; logic [7:0] a; logic [15:0] w16;` + c.body + `
endmodule
module leaf(input [7:0] d, output [7:0] q); endmodule
module wide(inout [15:0] p); endmodule`
		_, ds := elaborate(t, src, Options{})
		if got := codesOf(ds); got != c.want {
			t.Errorf("%s: got [%s], want [%s]\n%v", c.name, got, c.want, ds)
		}
	}
}

func TestImplicitNets(t *testing.T) {
	d := mustElab(t, `module top;
  logic [3:0] known;
  leaf u(.d(known), .q(out_net));
  leaf v(.d(in_net), .q());
  assign driven = known[0];
  leaf w(.*, .d(), .q());
endmodule
module leaf(input [3:0] d, output [3:0] q); endmodule`, Options{})
	var got []string
	for _, n := range d.Tops[0].ImplicitNets {
		got = append(got, n.Name+":"+itoa(n.Width))
	}
	// The connected nets take the width of the port they connect to.
	if strings.Join(got, ",") != "out_net:4,in_net:4,driven:1" && strings.Join(got, ",") != "driven:1,out_net:4,in_net:4" {
		t.Errorf("implicit nets = %v", got)
	}
	// With `default_nettype none they are errors.
	_, ds := elaborate(t, `module top; leaf u(.d(nope), .q()); assign x = 1; endmodule
module leaf(input d, output q); endmodule`, Options{DefaultNettype: "none"})
	if codesOf(ds) != "undeclared-identifier,undeclared-identifier" {
		t.Errorf("default_nettype none: %v", ds)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestInterfacePorts(t *testing.T) {
	d := mustElab(t, `interface bus_if(input clk); logic [7:0] data; modport master(output data); modport slave(input data); endinterface
module top;
  logic clk;
  bus_if b0(clk), b1(clk);
  producer p(.ifc(b0.master));
  consumer c(.ifc(b0));
  generic g(.ifc(b1));
  wrap w(b1);
endmodule
module producer(bus_if.master ifc); endmodule
module consumer(bus_if ifc); endmodule
module generic(interface ifc); endmodule
module wrap(bus_if ifc); consumer c(.ifc(ifc)); endmodule`, Options{})
	p := portOf(d.Find("top.p"), "ifc")
	if p.Interface == nil || p.Interface.Name != "b0" || p.Modport != "master" {
		t.Errorf("producer: %+v", p)
	}
	if portOf(d.Find("top.c"), "ifc").Interface.Name != "b0" || portOf(d.Find("top.g"), "ifc").Interface.Name != "b1" {
		t.Error("consumer/generic")
	}
	// An interface port passes through a level of hierarchy.
	if in := portOf(d.Find("top.w.c"), "ifc").Interface; in == nil || in.Path() != "top.b1" {
		t.Errorf("wrap.c: %+v", portOf(d.Find("top.w.c"), "ifc"))
	}

	cases := []struct{ name, conn, want string }{
		{"wrong interface", "other_if o(); consumer c(.ifc(o));", diag.CodeInterfacePortMismatch},
		{"not an interface", "logic v; consumer c(.ifc(v));", diag.CodeInterfacePortMismatch},
		{"no such modport", "consumer c(.ifc(b0.nosuch));", diag.CodeInterfacePortMismatch},
		{"expression", "consumer c(.ifc(1 + 2));", diag.CodeInterfacePortMismatch},
		{"fine", "consumer c(.ifc(b0));", ""},
	}
	for _, c := range cases {
		src := "interface bus_if; modport master(); endinterface interface other_if; endinterface\nmodule top; bus_if b0(); " + c.conn + " endmodule\nmodule consumer(bus_if ifc); endmodule"
		_, ds := elaborate(t, src, Options{})
		if got := codesOf(ds); got != c.want {
			t.Errorf("%s: got [%s], want [%s]\n%v", c.name, got, c.want, ds)
		}
	}
}

func TestBind(t *testing.T) {
	d := mustElab(t, `module top; cpu c0(); cpu c1(); other o(); endmodule
module cpu; logic [3:0] state; alu a(); endmodule
module alu; endmodule
module other; endmodule
module checker_m #(parameter N = 1) (input [3:0] st); endmodule
bind cpu checker_m #(.N(5)) chk (.st(state));
bind top.o checker_m on_o (.st(4'b0));
bind cpu : a checker_m in_alu (.st(4'b0));`, Options{})
	for _, path := range []string{"top.c0.chk", "top.c1.chk", "top.o.on_o", "top.c0.a.in_alu", "top.c1.a.in_alu"} {
		n := d.Find(path)
		if n == nil || n.Def.Name != "checker_m" {
			t.Errorf("%s is missing", path)
		}
	}
	if got := paramStr(d.Find("top.c1.chk"), "N"); got != "32'sh00000005" {
		t.Errorf("bound parameter N = %s", got)
	}
	// Connections are written in the target's scope.
	if b := portOf(d.Find("top.c0.chk"), "st"); b.Expr == nil || ast.ExprString(b.Expr) != "state" || b.ExprType.String() != "logic [3:0]" {
		t.Errorf("chk.st: %+v", b)
	}
	if d.Find("top.o.chk") != nil {
		t.Error("the module-name bind must not reach other modules")
	}
	// An unknown target is an error.
	_, ds := elaborate(t, "module top; endmodule module chk; endmodule bind nowhere chk c();", Options{})
	if codesOf(ds) != diag.CodeUnknownBindTarget {
		t.Errorf("unknown bind target: %v", ds)
	}
	// A bound module is not a top.
	d2 := mustElab(t, "module top; endmodule module chk; endmodule bind top chk c();", Options{})
	if len(d2.Tops) != 1 || d2.Tops[0].Name != "top" || d2.Find("top.c") == nil {
		t.Errorf("tree:\n%s", tree(d2))
	}
}

func TestResolveHier(t *testing.T) {
	d := mustElab(t, `module top;
  int top_sig;
  mid m0();
  genvar i;
  for (i = 0; i < 2; i++) begin : g
    leaf l();
    int in_blk;
  end
  leaf arr[2] ();
endmodule
module mid; int mid_sig; leaf l(); endmodule
module leaf; int lsig; endmodule`, Options{})
	l := d.Find("top.m0.l")
	cases := []struct {
		from  *Node
		path  string
		node  string
		sym   string
		rest  string
		found bool
	}{
		{l, "lsig", "top.m0.l", "lsig", "", true},
		{l, "mid_sig", "top.m0", "mid_sig", "", true}, // upward: the enclosing module's signal
		{l, "top_sig", "top", "top_sig", "", true},
		{l, "top.m0.mid_sig", "top.m0", "mid_sig", "", true},
		{l, "m0.l.lsig", "top.m0.l", "lsig", "", true},
		{d.Find("top"), "m0.l", "top.m0.l", "", "", true},
		{d.Find("top"), "g[1].l.lsig", "top.g[1].l", "lsig", "", true},
		{d.Find("top"), "g[1].in_blk", "top.g[1]", "in_blk", "", true},
		{d.Find("top"), "arr[1].lsig", "top.arr[1]", "lsig", "", true},
		{d.Find("top"), "top_sig.field.sub", "top", "top_sig", "field.sub", true},
		{l, "$root.top.top_sig", "top", "top_sig", "", true},
		{l, "nothing", "", "", "", false},
		{l, "m0.nothing", "", "", "", false},
		{l, "g.l", "", "", "", false}, // a loop block needs its index
	}
	for _, c := range cases {
		ref, ok := c.from.ResolveHier(strings.Split(c.path, "."))
		if c.path == "g[1].l.lsig" || c.path == "g[1].in_blk" || c.path == "arr[1].lsig" {
			ref, ok = c.from.ResolveHier(splitPath(c.path))
		}
		if ok != c.found {
			t.Errorf("%s: found=%v, want %v", c.path, ok, c.found)
			continue
		}
		if !ok {
			continue
		}
		sym := ""
		if ref.Sym != nil {
			sym = ref.Sym.Name
		}
		if ref.Node.Path() != c.node || sym != c.sym || strings.Join(ref.Rest, ".") != c.rest {
			t.Errorf("%s: node %s sym %q rest %q, want %s %q %q", c.path, ref.Node.Path(), sym, strings.Join(ref.Rest, "."), c.node, c.sym, c.rest)
		}
	}
	if ref, ok := d.ResolveHier([]string{"top", "m0", "mid_sig"}); !ok || ref.Node.Path() != "top.m0" {
		t.Errorf("Design.ResolveHier: %+v %v", ref, ok)
	}
	if _, ok := d.ResolveHier([]string{"nothing"}); ok {
		t.Error("Design.ResolveHier of a missing top")
	}
	if _, ok := d.ResolveHier(nil); ok {
		t.Error("empty path")
	}
	var nilNode *Node
	if _, ok := nilNode.ResolveHier([]string{"a"}); ok {
		t.Error("nil node")
	}
}

// Each instance of an array connects to a slice of a bus n times its width.
func TestInstanceArrayPortsTakeSlices(t *testing.T) {
	src := `module top;
  logic [7:0] bus8, out8; logic [3:0] bus4;
  bit1 a [7:0] (.d(bus8), .q(out8));
  bit1 b [7:0] (.d(bus4), .q(out8));
  bit1 c [7:0] (.d(1'b0), .q(out8));
endmodule
module bit1(input d, output q); endmodule`
	_, ds := elaborate(t, src, Options{})
	if len(ds) != 1 || ds[0].Code != diag.CodePortWidthMismatch || !strings.Contains(ds[0].Message, `not 4`) {
		t.Errorf("only the 4-bit bus on 8 instances is a mismatch: %v", ds)
	}
}

func TestOmittedPortsAreToldFromOpenOnes(t *testing.T) {
	d := mustElab(t, `module top(input a, output y);
  logic o, d, q, dbg;
  leaf named (.d(a), .q(y));
  leaf open (.d(a), .q(y), .dbg());
  leaf pos (a, y);
  leaf wild (.*);
endmodule
module leaf(input d, output q, output dbg); endmodule`, Options{})
	omitted := func(path string) string {
		var names []string
		for _, b := range d.Find(path).Ports {
			if b.Omitted {
				names = append(names, b.Name)
			}
		}
		return strings.Join(names, ",")
	}
	for path, want := range map[string]string{"top.named": "dbg", "top.open": "", "top.pos": "dbg", "top.wild": ""} {
		if got := omitted(path); got != want {
			t.Errorf("%s: omitted [%s], want [%s]", path, got, want)
		}
	}
}

const ifaceArraySrc = `interface bus_if;
  logic v;
  modport mo (output v);
  modport mi (input v);
endinterface
module leaf (bus_if.mi b);
endmodule
module mid (bus_if.mi b);
  leaf l (.b(b));
endmodule
`

func TestInterfaceArrayElements(t *testing.T) {
	d := mustElab(t, ifaceArraySrc+`module top;
  localparam int K = 1;
  bus_if bus [3:0] ();
  bus_if up [0:3] ();
  bus_if grid [1:0][1:0] ();
  bus_if single ();
  leaf u_ok (.b(single));
  leaf u0   (.b(bus[0]));
  leaf u1   (.b(bus[K]));
  leaf u2   (.b(bus[2].mi));
  leaf u3   (.b(grid[1][0]));
  leaf u5   (.b((up[3])));
  mid  u4   (.b(bus[3]));
  for (genvar i = 0; i < 4; i++) begin : g
    leaf u (.b(bus[i]));
  end
  begin : blk
    leaf s (.b(single.mi));
  end
endmodule`, Options{})
	want := map[string]string{
		"top.u_ok": "top.single", "top.u0": "top.bus[0]", "top.u1": "top.bus[1]",
		"top.u2": "top.bus[2]", "top.u3": "top.grid[1][0]", "top.u5": "top.up[3]",
		"top.u4.l": "top.bus[3]", "top.blk.s": "top.single",
	}
	for i := 0; i < 4; i++ {
		want["top.g["+itoa(i)+"].u"] = "top.bus[" + itoa(i) + "]"
	}
	for path, w := range want {
		n := d.Find(path)
		if n == nil {
			t.Errorf("%s: no node", path)
			continue
		}
		b := portOf(n, "b")
		if b.Interface == nil || b.Interface.Path() != w || b.Modport != "mi" {
			t.Errorf("%s: interface %v modport %q, want %s.mi", path, b.Interface, b.Modport, w)
		}
	}
}

func TestInterfaceArrayElementErrors(t *testing.T) {
	cases := []struct{ name, conn, want string }{
		{"out of range", "leaf u (.b(bus[4]));", diag.CodeInterfacePortMismatch},
		{"not constant", "logic [1:0] n; leaf u (.b(bus[n]));", diag.CodeNotConstant},
		{"no such modport", "leaf u (.b(bus[0].nosuch));", diag.CodeInterfacePortMismatch},
		{"slice", "leaf u (.b(grid[1]));", diag.CodeInterfacePortMismatch},
		{"too many indices", "leaf u (.b(bus[1][0]));", diag.CodeInterfacePortMismatch},
		{"whole array", "leaf u (.b(bus));", diag.CodeInterfacePortMismatch},
		{"no knock-on below", "mid u (.b(bus[9]));", diag.CodeInterfacePortMismatch},
		{"no knock-on two levels", "outer u (.b(nosuch[0]));", diag.CodeInterfacePortMismatch},
		{"fine", "leaf u (.b(bus[3]));", ""},
	}
	for _, c := range cases {
		src := ifaceArraySrc + "module outer (bus_if.mi b); mid m (.b(b)); endmodule\nmodule top; bus_if bus [3:0] (); bus_if grid [1:0][1:0] (); outer keep (.b(bus[0])); " + c.conn + " endmodule"
		_, ds := elaborate(t, src, Options{})
		if got := codesOf(ds); got != c.want {
			t.Errorf("%s: got [%s], want [%s]\n%v", c.name, got, c.want, ds)
		}
	}
	_, ds := elaborate(t, ifaceArraySrc+"module top; bus_if bus [3:0] (); mid keep (.b(bus[0])); leaf u (.b(bus[4])); endmodule", Options{})
	if len(ds) != 1 || !strings.Contains(ds[0].Message, "index 4 is outside bus[3:0]") {
		t.Errorf("out of range message: %v", ds)
	}
}

// TestTypeParameterPorts types a port declared with a type parameter by the
// instance's value of it: its override, or its default resolved with the
// instance's parameters (LRM 6.20.3).
func TestTypeParameterPorts(t *testing.T) {
	src := `
typedef enum logic [1:0] { A, B } op_t;
module leaf #(parameter int W = 4, parameter type T = logic [W-1:0], parameter type D = int) (input T i, input D d, output D o);
  assign o = d;
endmodule
module top;
  logic [7:0] c; op_t e, f; int n;
  leaf #(.W(8), .D(op_t)) u0 (.i(c), .d(e), .o(f));
  leaf u1 (.i(c[3:0]), .d(1), .o(n));
endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	for _, d := range ds {
		if d.Severity == diag.Error || d.Code == diag.CodePortWidthMismatch {
			t.Errorf("unexpected: %s", d)
		}
	}
}

// TestTypeOverrideFromParameterizedScope passes down a type whose width
// depends on the instantiating module's parameters: the override is resolved
// with that module's values, so both sides see one type.
func TestTypeOverrideFromParameterizedScope(t *testing.T) {
	src := `
module leaf #(parameter type req_t = logic) (input req_t r, output req_t o);
  assign o = r;
endmodule
module core #(parameter int W = 4);
  typedef struct packed { logic [W-1:0] a; logic v; } req_t;
  req_t r, o;
  leaf #(.req_t(req_t)) u (.r(r), .o(o));
endmodule
module top; core #(.W(8)) c (); endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	for _, d := range ds {
		t.Errorf("unexpected: %s", d)
	}
}

// TestAggregateTypeParameterValue passes down a localparam type written as an
// inline struct whose width follows a parameter, as cva6 does.
func TestAggregateTypeParameterValue(t *testing.T) {
	src := `
module leaf #(parameter type req_t = logic) (input req_t r, output req_t o);
  assign o = r;
endmodule
module core #(parameter int W = 4);
  localparam type req_t = struct packed { logic [W-1:0] a; logic v; };
  req_t r, o;
  leaf #(.req_t(req_t)) u (.r(r), .o(o));
endmodule
module top; core #(.W(8)) c (); endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	for _, d := range ds {
		t.Errorf("unexpected: %s", d)
	}
}

// TestInheritedPortDirection connects ports that inherit their direction and
// type from the port before them (LRM 23.2.2.3): "b" is an 8-bit output, so a
// constant cannot drive it and an 8-bit variable takes it without a width
// mismatch.
func TestInheritedPortDirection(t *testing.T) {
	src := `
module leaf (input logic [7:0] a, output logic [7:0] q, b);
  assign q = a; assign b = a;
endmodule
module top; logic [7:0] x, y, z; leaf u (.a(x), .q(y), .b(z)); leaf v (.a(x), .q(y), .b(1)); endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	got := codesOf(ds)
	if got != "invalid-output-connection" {
		t.Errorf("got %q, want one invalid-output-connection", got)
	}
}

// TestInheritedDirectionOnly connects ports that write a data type or port
// kind but no direction: each takes only the direction of the port before it
// (LRM 23.2.2.3), so "ov", "d" and "w" are outputs a constant cannot drive,
// and their own types stay theirs (a 4-bit "d" takes a 4-bit variable).
func TestInheritedDirectionOnly(t *testing.T) {
	src := `
typedef logic [3:0] nib;
module leaf (output nib r, logic ov, output logic f, nib d, wire w, input logic a);
  assign r = {4{a}}; assign ov = a; assign f = a; assign d = r; assign w = a;
endmodule
module top;
  nib x, d; logic y, z, w; logic a;
  leaf ok (.r(x), .ov(y), .f(z), .d(d), .w(w), .a(a));
  leaf bad (.r(x), .ov(1'b0), .f(z), .d(4'd0), .w(1'b1), .a(a));
endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	got := codesOf(ds)
	want := "invalid-output-connection,invalid-output-connection,invalid-output-connection"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// TestUpwardReferences checks hierarchical names whose first component is
// found above the instance (LRM 23.8): by instance name or module name, and
// reports one that is not. A module never instantiated is not checked.
func TestUpwardReferences(t *testing.T) {
	src := `
module checker_m; initial $display(guts.link.cnt, harness.guts.link.cnt); endmodule
module link_m; int cnt; endmodule
module guts_m; link_m link(); endmodule
module harness; guts_m guts(); checker_m chk(); endmodule
module typo_m; initial $display(nosuch.x); endmodule
module top2; typo_m t(); endmodule
module never_m; initial $display(gone.x); endmodule`
	c := compile(t, map[string]string{"t.sv": src})
	c.Model().CheckNames() // binding finds the names; elaboration checks them
	_, ds := Elaborate(context.Background(), c, Options{Tops: []string{"harness", "top2"}})
	var got []string
	for _, d := range ds {
		got = append(got, d.Message)
	}
	if len(got) != 1 || !strings.Contains(got[0], `"nosuch.x"`) || !strings.Contains(got[0], "top2.t") {
		t.Errorf("got %q, want one error for nosuch.x in top2.t", got)
	}
}

// TestHierarchicalNameIntoInstance reads a port of a child instance whose
// definition's default parameters would give it an empty range: the name is
// that instance's, so nothing is reported (LRM 23.6).
func TestHierarchicalNameIntoInstance(t *testing.T) {
	src := `
module stage #(parameter int unsigned N = 0) (input logic [N-1:0] v); endmodule
module probe (input logic [3:0] x); endmodule
module top;
  logic [3:0] a;
  stage #(.N(4)) u (.v(a));
  probe p (.x(u.v));
endmodule`
	if _, ds := elaborate(t, src, Options{Tops: []string{"top"}}); len(ds) != 0 {
		t.Errorf("unexpected: %v", ds)
	}
}

// TestBitsOfTypeParameter evaluates "$bits(T)" in each instance by the type T
// is given there: an override from a local type parameter of the parent, or
// the default (LRM 6.20.3, 20.6.2).
func TestBitsOfTypeParameter(t *testing.T) {
	src := `
module btb #(parameter type pred_t = logic) (output pred_t p);
  localparam int W = $bits(pred_t);
endmodule
module front #(parameter int V = 8);
  localparam type pred_t = struct packed { logic valid; logic [V-1:0] target; };
  pred_t p;
  logic q;
  btb #(.pred_t(pred_t)) u (.p(p));
  btb d (.p(q));
endmodule`
	d, ds := elaborate(t, src, Options{Tops: []string{"front"}})
	if len(ds) != 0 {
		t.Fatalf("unexpected: %v", ds)
	}
	for inst, want := range map[string]int64{"u": 9, "d": 1} {
		p, ok := d.Tops[0].Child(inst).Param("W")
		got, isInt := p.Value.Int64()
		if !ok || !p.Valid || !isInt || got != want {
			t.Errorf("%s: W = %v, want %d", inst, p.Value, want)
		}
	}
}

// TestBitsOfLocalStructInOverride passes "$bits(s_t)" to a child, with s_t a
// struct whose members are sized by the parent's parameters: each parent
// instance sizes it by its own values, even with no defaults (LRM 6.20.1).
func TestBitsOfLocalStructInOverride(t *testing.T) {
	src := `
module mem #(parameter width_p) (); logic [width_p-1:0] m; endmodule
module eng #(parameter id_width_p, parameter data_width_p) ();
  typedef struct packed { logic [id_width_p-1:0] id; logic [data_width_p-1:0] data; } req_s;
  mem #(.width_p($bits(req_s))) u ();
endmodule
module top; eng #(.id_width_p(2), .data_width_p(8)) a (); eng #(.id_width_p(4), .data_width_p(4)) b (); endmodule`
	d, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	if len(ds) != 0 {
		t.Fatalf("unexpected: %v", ds)
	}
	for inst, want := range map[string]int64{"a": 10, "b": 8} {
		p, ok := d.Tops[0].Child(inst).Child("u").Param("width_p")
		got, isInt := p.Value.Int64()
		if !ok || !p.Valid || !isInt || got != want {
			t.Errorf("%s.u: width_p = %v, want %d", inst, p.Value, want)
		}
	}
}

// TestInstanceArrayElements connects an array of instances to unpacked arrays
// with one element for each instance (LRM 23.3.3.5): each instance takes its
// element, through inputs and outputs alike. An array of the wrong size, or of
// elements that do not fit the port, is still an error, and so is the whole
// array given to a plain instance.
func TestInstanceArrayElements(t *testing.T) {
	src := `
module enc (input wire [7:0] oh, output reg [2:0] idx, output reg v);
  always_comb begin idx = 0; v = |oh; end
endmodule
module top;
  logic [7:0] m [3:0];
  logic [2:0] i [3:0];
  logic vv [0:3];
  logic [3:0][7:0] pk;
  logic [2:0] short [2:0];
  logic [2:0] wide [3:0][1:0];
  enc e [3:0] (.oh(m), .idx(i), .v(vv));
  enc f [3:0] (.oh(pk), .idx(), .v());
  enc g [1:4] (.oh(m[0]), .idx(), .v());
  enc h [3:0] (.oh(m), .idx(short), .v());
  enc k [3:0] (.oh(m), .idx(wide), .v());
  enc one (.oh(m), .idx(), .v());
endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	var got []string
	for _, d := range ds {
		got = append(got, fmt.Sprintf("%d:%s", d.Range.Line, d.Code))
	}
	want := "14:incompatible-types 15:incompatible-types 16:incompatible-types"
	if strings.Join(got, " ") != want {
		t.Errorf("got %q, want %q", strings.Join(got, " "), want)
	}
}

// TestParameterFromInterfaceArray: "p.W" on an interface port array is one
// error, the member's (an element must be selected, LRM 25.10), raised by the
// member check, which elaborate does not run; the parameter it leaves without
// a value is not reported again. A parameter with no default at all still is.
func TestParameterFromInterfaceArray(t *testing.T) {
	src := `interface ifc #(parameter W = 8); logic [W-1:0] d; endinterface
module sub (ifc p[2]);
  localparam A = p.W;
  localparam B = p[0].W;
  localparam C;
endmodule
module top; ifc i[2] (); sub u (.p(i)); endmodule`
	_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	var got []string
	for _, d := range ds {
		got = append(got, fmt.Sprintf("%d:%s", d.Range.Line, d.Code))
	}
	slices.Sort(got)
	if want := "4:not-constant"; strings.Join(got, " ") != want {
		t.Errorf("got %v, want %s", got, want)
	}
}

// Connection rules of LRM 23.3: implicit names, inout and ref kinds, repeated
// parameter overrides and instance array widths.
func TestConnectionRulesOfChapter23(t *testing.T) {
	cases := []struct {
		name, src string
		want      bool
	}{
		{"implicit port without a signal", "module sub (input a); endmodule module top; sub u (.a); endmodule", true},
		{"implicit port with a signal", "module sub (input a); endmodule module top; logic a; sub u (.a); endmodule", false},
		{"implicit port of another width", "module sub (input logic [3:0] a); endmodule module top; logic [7:0] a; sub u (.a); endmodule", true},
		{"repeated override", "module sub #(parameter int P = 1) (); endmodule module top; sub #(.P(1), .P(2)) u (); endmodule", true},
		{"inout to a variable", "module sub (inout wire c); endmodule module top; logic y; sub u (.c(y)); endmodule", true},
		{"inout to a net", "module sub (inout wire c); endmodule module top; wire y; sub u (.c(y)); endmodule", false},
		{"ref to a net", "module sub (ref logic a); endmodule module top; wire w; sub u (.a(w)); endmodule", true},
		{"instance array width", "module sub (input logic [1:0] a); endmodule module top; logic [4:0] x; sub u [2:0] (.a(x)); endmodule", true},
		{"instance array slices", "module sub (input logic [1:0] a); endmodule module top; logic [5:0] x; sub u [2:0] (.a(x)); endmodule", false},
	}
	for _, c := range cases {
		_, ds := elaborate(t, c.src, Options{})
		errs := 0
		for _, d := range ds {
			if d.Severity == diag.Error {
				errs++
			}
		}
		if (errs > 0) != c.want {
			t.Errorf("%s: %v, want error: %v", c.name, ds, c.want)
		}
	}
}

// An instance of a primitive has a terminal for each port and at most two
// delays (LRM 29.8).
func TestPrimitiveInstances(t *testing.T) {
	for src, want := range map[string]bool{
		"primitive p (output y, input a, b); table 0 0 : 0; endtable endprimitive module m; wire a, y; p u (y, a); endmodule":       true,
		"primitive p (output y, input a); table 0 : 1; endtable endprimitive module m; wire a, y; p #(1, 2, 3) u (y, a); endmodule": true,
		"primitive p (output y, input a); table 0 : 1; endtable endprimitive module m; wire a, y; p #(1, 2) u (y, a); endmodule":    false,
	} {
		_, ds := elaborate(t, src, Options{})
		errs := 0
		for _, d := range ds {
			if d.Severity == diag.Error {
				errs++
			}
		}
		if (errs > 0) != want {
			t.Errorf("%s: %v, want error: %v", src, ds, want)
		}
	}
}

// ".*" connects a port to the signal of its name; with none, the port's
// default value is used, and a port without one is an error (LRM 23.3.2.4).
func TestWildcardNeedsASignalOrDefault(t *testing.T) {
	_, ds := elaborate(t, `module top; logic a; leaf u(.*); endmodule
module leaf(input a, input b); endmodule`, Options{})
	if len(ds) != 1 || ds[0].Severity != diag.Error || !strings.Contains(ds[0].Message, `"b"`) {
		t.Errorf("a port with no signal and no default: %v", ds)
	}
	mustElabLenient(t, `module top; logic a; leaf u(.*); endmodule
module leaf(input a, input b = 1'b0); endmodule`)
	mustElabLenient(t, `module top; logic a; leaf u(.*, .b()); endmodule
module leaf(input a, input b); endmodule`)
}

// TestUpwardTaskAndFunctionCalls resolves calls by a simple name that no scope
// around them declares in the scopes above each instance (LRM 23.8, 23.8.1),
// and dotted ones through an instance found upward (LRM 23.8), checking the
// arguments against what each finds. A call no instance can resolve, one
// whose task is only in a sibling, one resolved in one parent but not the
// other, and calls with the wrong number of arguments are reported.
func TestUpwardTaskAndFunctionCalls(t *testing.T) {
	src := `
module leaf;
  int n;
  initial begin
    n = f(1) + g(2);
    poke(n);
    n = o.get();
    o.put(n);
  end
endmodule
module mid; leaf l (); endmodule
module other;
  function automatic int get(); return 1; endfunction
  task automatic put(input int v); endtask
endmodule
module top;
  function automatic int f(int a); return a; endfunction
  task automatic poke(input int v); endtask
  other o ();
  if (1) begin : b
    function automatic int g(int a); return a; endfunction
    mid m ();
  end
endmodule
module sib; function automatic int s(); return 0; endfunction endmodule
module bad;
  int n;
  initial begin
    n = s();
    n = f(1, 2);
    o.put();
    one(n);
  end
endmodule
module p1; task automatic one(input int v); endtask bad x (); endmodule
module p2; bad x (); endmodule
module top2;
  function automatic int f(int a); return a; endfunction
  other o ();
  sib y ();
  p1 a ();
  p2 c ();
endmodule`
	c := compile(t, map[string]string{"t.sv": src})
	if ds := c.Model().CheckNames(); len(ds) != 0 {
		t.Fatalf("the name check reports what only elaboration can tell: %v", ds)
	}
	_, ds := Elaborate(context.Background(), c, Options{Tops: []string{"top", "top2"}})
	var got []string
	for _, d := range ds {
		got = append(got, fmt.Sprintf("%d %s %s", d.Range.Line, d.Clause, d.Message))
	}
	want := []string{
		`28 23.8.1 task or function "s" is not declared, here or in a module above top2.a.x`,
		`29 13.5 "f" takes 1 arguments, 2 given`,
		`30 13.5.3 call of "put" leaves argument v without a value`,
		`31 23.8.1 task or function "one" is not declared, here or in a module above top2.c.x`,
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestUpwardCallsCheckedAsLocalOnes checks a call resolved upward (LRM 23.8,
// 23.8.1) as a call of what it finds: a void function or task used as a
// value, an argument that does not fit its formal and a task called from a
// function are reported (LRM 13.3, 13.4, 13.4.1, 13.5), as is a dotted call of
// something that is not a task or function (LRM 13.5). Their legal forms are
// not.
func TestUpwardCallsCheckedAsLocalOnes(t *testing.T) {
	src := `
class C; endclass
module other;
  int v;
  function void ovf(int a); endfunction
  task automatic ot(input int a); endtask
endmodule
module child;
  C h; int n;
  initial begin
    n = vf(1);
    n = t(1);
    n = f(h);
    n = o.ovf(1);
    o.v(1);
    vf(1); t(1); n = f(2); void'(f(3)); o.ovf(1); o.ot(n);
  end
  function automatic int g(); t(1); return 0; endfunction
  function automatic void k(); fork t(1); join_none endfunction
endmodule
module top;
  function automatic int f(int a); return a; endfunction
  function void vf(int a); endfunction
  task automatic t(input int a); endtask
  other o ();
  child c ();
endmodule`
	c := compile(t, map[string]string{"t.sv": src})
	if ds := c.Model().CheckNames(); len(ds) != 0 {
		t.Fatalf("the name check reports what only elaboration can tell: %v", ds)
	}
	_, ds := Elaborate(context.Background(), c, Options{Tops: []string{"top"}, CheckAssignments: true})
	var got []string
	for _, d := range ds {
		got = append(got, fmt.Sprintf("%d %s %s", d.Range.Line, d.Clause, d.Message))
	}
	want := []string{
		`10 13.4.1 cannot assign void to int`,
		`11 13.4.1 cannot assign void to int`,
		`12 8.14 cannot assign C to int`,
		`13 13.4.1 cannot assign void to int`,
		`14 13.5 "o.v" is not a task or function, and cannot be called`,
		`17 13.4 function "g" calls the task "t", which may block`,
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A module with "(.*)" has the ports that its extern declaration lists, also where
// that only names them and the body declares them (LRM 23.5).
func TestConnectionsToListedExternPorts(t *testing.T) {
	const m = "module m(.*); input a; output b; assign b = a; endmodule\nmodule top; wire x, y;\n"
	for _, r := range []struct {
		name, src string
		want      []string
	}{
		{"by order", "extern module m(a, b); " + m + "m u(x, y); endmodule", nil},
		{"by name", "extern module m(a, b); " + m + "m u(.a(x), .b(y)); endmodule", nil},
		{"a null port", "extern module m(a, , b); " + m + "m u(x, , y); endmodule", nil},
		{"one too many", "extern module m(a, , b); " + m + "m u(x, , y, x); endmodule", []string{"too-many-ports"}},
		{"another name", "extern module m(a, b); " + m + "m u(.a(x), .c(y)); endmodule", []string{"unknown-port"}},
	} {
		_, ds := elaborate(t, r.src, Options{})
		var got []string
		for _, d := range ds {
			got = append(got, d.Code)
		}
		if !slices.Equal(got, r.want) {
			t.Errorf("%s: %v, want %v\n%v", r.name, got, r.want, ds)
		}
	}
}
