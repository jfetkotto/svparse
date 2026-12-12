package elab

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

const ifacePortArraySrc = `interface bus_if;
  logic v;
  modport mi (input v);
endinterface
interface other_if;
endinterface
module leaf (bus_if.mi b);
endmodule
module many (bus_if.mi b [3:0]);
  leaf l2 (.b(b[2]));
  for (genvar i = 0; i < 4; i++) begin : g
    leaf u (.b(b[i]));
  end
endmodule
module up4 (bus_if.mi b [0:3]);
endmodule
module pair (bus_if.mi p [1:0]);
  leaf l (.b(p[0]));
endmodule
module sq (bus_if.mi q [1:0][1:0]);
  leaf l (.b(q[0][1]));
endmodule
module relay (bus_if.mi r [3:0]);
  many m (.b(r));
endmodule
`

// elementsOf lists a binding's port elements as "port=instance path".
func elementsOf(b *PortBinding) string {
	var out []string
	for _, el := range b.Elements {
		out = append(out, el.Name+"="+el.Interface.Path())
	}
	return strings.Join(out, " ")
}

func TestInterfacePortArrays(t *testing.T) {
	d := mustElab(t, ifacePortArraySrc+`module top;
  bus_if bus [3:0] ();
  bus_if grid [1:0][1:0] ();
  many  u_whole (.b(bus));
  up4   u_rev   (.b(bus));
  pair  u_slice (.p(grid[1]));
  pair  u_part  (.p(bus[2:1].mi));
  sq    u_two   (.q(grid));
  relay u_relay (.r(bus));
  for (genvar k = 0; k < 2; k++) begin : gs
    pair u (.p(grid[k]));
  end
endmodule`, Options{})
	cases := []struct{ path, port, want string }{
		{"top.u_whole", "b", "b[3]=top.bus[3] b[2]=top.bus[2] b[1]=top.bus[1] b[0]=top.bus[0]"},
		// Left to right: b[0] takes bus[3], the leftmost element.
		{"top.u_rev", "b", "b[0]=top.bus[3] b[1]=top.bus[2] b[2]=top.bus[1] b[3]=top.bus[0]"},
		{"top.u_slice", "p", "p[1]=top.grid[1][1] p[0]=top.grid[1][0]"},
		// A modport chosen on a slice applies to each element (LRM 25.5).
		{"top.u_part", "p", "p[1]=top.bus[2] p[0]=top.bus[1]"},
		{"top.u_two", "q", "q[1][1]=top.grid[1][1] q[1][0]=top.grid[1][0] q[0][1]=top.grid[0][1] q[0][0]=top.grid[0][0]"},
		{"top.u_relay.m", "b", "b[3]=top.bus[3] b[2]=top.bus[2] b[1]=top.bus[1] b[0]=top.bus[0]"},
		{"top.gs[0].u", "p", "p[1]=top.grid[0][1] p[0]=top.grid[0][0]"},
	}
	for _, c := range cases {
		n := d.Find(c.path)
		if n == nil {
			t.Errorf("%s: no node", c.path)
			continue
		}
		b := portOf(n, c.port)
		if got := elementsOf(b); got != c.want || b.Interface != nil || b.Modport != "mi" {
			t.Errorf("%s.%s: elements %q modport %q, want %q", c.path, c.port, got, b.Modport, c.want)
		}
	}
	// Elements of an array port used inside the module.
	single := map[string]string{
		"top.u_whole.l2":     "top.bus[2]",
		"top.u_whole.g[1].u": "top.bus[1]",
		"top.u_slice.l":      "top.grid[1][0]",
		"top.u_two.l":        "top.grid[0][1]",
		"top.u_relay.m.l2":   "top.bus[2]",
		"top.gs[1].u.l":      "top.grid[1][0]",
	}
	for path, want := range single {
		n := d.Find(path)
		if n == nil {
			t.Errorf("%s: no node", path)
			continue
		}
		if b := portOf(n, "b"); b.Interface == nil || b.Interface.Path() != want {
			t.Errorf("%s: bound to %v, want %s", path, b.Interface, want)
		}
	}
}

func TestInterfacePortArrayErrors(t *testing.T) {
	cases := []struct{ name, conn, want, msg string }{
		{"wrong size", "many u (.b(half));", diag.CodeInterfacePortMismatch, "is an array of [4] interfaces, but half is [2]"},
		{"wrong shape", "many u (.b(grid));", diag.CodeInterfacePortMismatch, "but grid is [2][2]"},
		{"single to array", "many u (.b(one));", diag.CodeInterfacePortMismatch, "but one is a single interface instance"},
		{"element to array", "many u (.b(bus[1]));", diag.CodeInterfacePortMismatch, "but bus[1] is a single interface instance"},
		{"array to single", "leaf u (.b(bus));", diag.CodeInterfacePortMismatch, "is a single interface, but bus is an array"},
		{"slice to single", "leaf u (.b(grid[1]));", diag.CodeInterfacePortMismatch, "is a single interface, but grid[1] is an array"},
		{"slice out of range", "pair u (.p(grid[5]));", diag.CodeInterfacePortMismatch, "index 5 is outside grid[1:0]"},
		{"wrong interface", "many u (.b(others));", diag.CodeInterfacePortMismatch, `expects interface "bus_if", not "other_if"`},
		{"not an interface", "logic [3:0] w; many u (.b(w));", diag.CodeInterfacePortMismatch, `"w" is not an array of interface instances`},
		{"no such modport on array", "any_modport u (.b(bus.nope));", diag.CodeInterfacePortMismatch, `interface "bus_if" has no modport "nope"`},
		{"no such modport on a slice", "pair u (.p(bus[1:0].nope));", diag.CodeInterfacePortMismatch, `interface "bus_if" has no modport "nope"`},
		{"slice with modport, wrong size", "pair u (.p(bus[2:0].mi));", diag.CodeInterfacePortMismatch, "is an array of [2] interfaces, but bus[2 : 0].mi is [3]"},
		{"port element out of range", "bad_use u (.b(bus));", diag.CodeInterfacePortMismatch, "index 7 is outside b[3:0]"},
		{"no knock-on below", "relay u (.r(half));", diag.CodeInterfacePortMismatch, "but half is [2]"},
		{"fine", "many u (.b(bus));", "", ""},
	}
	for _, c := range cases {
		src := ifacePortArraySrc + "module any_modport (bus_if b [3:0]); endmodule\n" + "module bad_use (bus_if.mi b [3:0]); leaf l (.b(b[7])); endmodule\n" +
			"module top; bus_if bus [3:0] (); bus_if half [1:0] (); bus_if grid [1:0][1:0] (); bus_if one (); other_if others [3:0] ();\n" +
			"  many keep_m (.b(bus)); up4 keep_u (.b(bus)); pair keep_p (.p(grid[0])); sq keep_s (.q(grid)); relay keep_r (.r(bus));\n" +
			"  " + c.conn + "\nendmodule"
		_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
		if got := codesOf(ds); got != c.want {
			t.Errorf("%s: got [%s], want [%s]\n%v", c.name, got, c.want, ds)
			continue
		}
		if c.msg != "" && !strings.Contains(ds[0].Message, c.msg) {
			t.Errorf("%s: message %q, want it to contain %q", c.name, ds[0].Message, c.msg)
		}
	}
}

// An interface array connected to an instance array is split across it, one
// element (or, for an array port, one part) to each instance (LRM 23.3.3.5).
func TestInterfaceArraysAcrossInstanceArrays(t *testing.T) {
	d := mustElab(t, ifacePortArraySrc+`module top;
  bus_if bus [3:0] ();
  bus_if grid [1:0][1:0] ();
  bus_if single ();
  leaf u [3:0] (.b(bus));
  leaf r [0:3] (.b(bus));
  leaf s [1:0] (.b(grid[1]));
  leaf t [1:0][1:0] (.b(grid));
  leaf c [1:0] (.b(single));
  leaf k [1:0] (.b(bus[2]));
  pair w [1:0] (.p(grid));
  many m [1:0] (.b(bus));
  for (genvar i = 0; i < 2; i++) begin : g
    leaf v [1:0] (.b(grid[i]));
  end
endmodule`, Options{Tops: []string{"top"}})
	single := map[string]string{
		"top.u[3]": "top.bus[3]", "top.u[0]": "top.bus[0]",
		// Left to right: r[0] takes bus[3], the leftmost element.
		"top.r[0]": "top.bus[3]", "top.r[3]": "top.bus[0]",
		"top.s[1]": "top.grid[1][1]", "top.s[0]": "top.grid[1][0]",
		"top.t[0][1]": "top.grid[0][1]", "top.t[1][0]": "top.grid[1][0]",
		// One instance, or one element, is shared by every copy.
		"top.c[1]": "top.single", "top.c[0]": "top.single",
		"top.k[1]": "top.bus[2]", "top.k[0]": "top.bus[2]",
		"top.g[1].v[0]": "top.grid[1][0]", "top.g[0].v[1]": "top.grid[0][1]",
	}
	for path, want := range single {
		n := d.Find(path)
		if n == nil {
			t.Errorf("%s: no node", path)
			continue
		}
		if b := portOf(n, "b"); b.Interface == nil || b.Interface.Path() != want {
			t.Errorf("%s: bound to %v, want %s", path, b.Interface, want)
		}
	}
	arrays := []struct{ path, port, want string }{
		{"top.w[1]", "p", "p[1]=top.grid[1][1] p[0]=top.grid[1][0]"},
		{"top.w[0]", "p", "p[1]=top.grid[0][1] p[0]=top.grid[0][0]"},
		// The port takes the whole array: every copy gets all of it.
		{"top.m[0]", "b", "b[3]=top.bus[3] b[2]=top.bus[2] b[1]=top.bus[1] b[0]=top.bus[0]"},
		{"top.m[1]", "b", "b[3]=top.bus[3] b[2]=top.bus[2] b[1]=top.bus[1] b[0]=top.bus[0]"},
	}
	for _, c := range arrays {
		n := d.Find(c.path)
		if n == nil {
			t.Errorf("%s: no node", c.path)
			continue
		}
		if got := elementsOf(portOf(n, c.port)); got != c.want {
			t.Errorf("%s.%s: %q, want %q", c.path, c.port, got, c.want)
		}
	}
	// Inside a copy, the port's elements are the ones it was given.
	if b := portOf(d.Find("top.w[0].l"), "b"); b.Interface == nil || b.Interface.Path() != "top.grid[0][0]" {
		t.Errorf("top.w[0].l: bound to %v, want top.grid[0][0]", b.Interface)
	}
}

func TestInterfaceArraysAcrossInstanceArrayErrors(t *testing.T) {
	cases := []struct{ name, conn, msg string }{
		{"size", "leaf u [2:0] (.b(bus));", `instance array "u" is [3], but bus is [4]`},
		{"shape", "leaf u [3:0] (.b(grid));", `instance array "u" is [4], but grid is [2][2]`},
		{"array port", "pair w [2:0] (.p(grid));", `instance array "w" is [3], but grid is [2][2]`},
		{"slice out of range", "leaf u [1:0] (.b(grid[5]));", "index 5 is outside grid[1:0]"},
	}
	for _, c := range cases {
		src := ifacePortArraySrc + "module top; bus_if bus [3:0] (); bus_if grid [1:0][1:0] ();\n" +
			"  many keep_m (.b(bus)); up4 keep_u (.b(bus)); pair keep_p (.p(grid[0])); sq keep_s (.q(grid)); relay keep_r (.r(bus));\n" +
			"  " + c.conn + "\nendmodule"
		_, ds := elaborate(t, src, Options{Tops: []string{"top"}})
		if len(ds) == 0 {
			t.Errorf("%s: no diagnostic", c.name)
			continue
		}
		for _, x := range ds {
			if x.Code != diag.CodeInterfacePortMismatch || !strings.Contains(x.Message, c.msg) {
				t.Errorf("%s: %v, want every diagnostic to say %q", c.name, x, c.msg)
			}
		}
	}
}

// TestInterfaceArraySlice connects a slice of an interface instance array to
// an interface array port, element by element from the slice's left bound,
// and refuses one of the wrong size.
func TestInterfaceArraySlice(t *testing.T) {
	src := `
interface flit_if; logic valid; endinterface
module demux (flit_if s[2]); endmodule
module top;
  flit_if f[4]();
  demux u (.s(f[1:2]));
  demux d (.s(f[3:2]));
  demux bad (.s(f[0:2]));
endmodule`
	d, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	if got := codesOf(ds); got != "interface-port-mismatch" {
		t.Fatalf("got %q, want one interface-port-mismatch: %v", got, ds)
	}
	for inst, want := range map[string]string{"u": "s[0]=f[1] s[1]=f[2]", "d": "s[0]=f[3] s[1]=f[2]"} {
		n := d.Tops[0].Child(inst)
		var got []string
		for _, el := range n.Ports[0].Elements {
			got = append(got, el.Name+"="+el.Interface.Name)
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%s: got %q, want %q", inst, strings.Join(got, " "), want)
		}
	}
}

// A modport selected in the connection applies to every element of the array,
// as it does to a single interface (LRM 25.5).
func TestModportOnConnectedInterfaceArray(t *testing.T) {
	d := mustElab(t, ifacePortArraySrc+`module open (bus_if b [3:0]); endmodule
module down (bus_if b [3:0]); open u (.b(b.mi)); endmodule
module top;
  bus_if bus [3:0] ();
  bus_if grid [1:0][1:0] ();
  open u_whole (.b(bus.mi));
  open u_none  (.b(bus));
  many u_both  (.b(bus.mi));
  pair u_row   (.p(grid[0].mi));
  down u_down  (.b(bus));
endmodule`, Options{Tops: []string{"top"}})
	for _, c := range []struct{ path, port, modport, first string }{
		{"top.u_whole", "b", "mi", "top.bus[3]"},
		{"top.u_none", "b", "", "top.bus[3]"},
		{"top.u_both", "b", "mi", "top.bus[3]"},
		{"top.u_row", "p", "mi", "top.grid[0][1]"},
		{"top.u_down.u", "b", "mi", "top.bus[3]"},
	} {
		b := portOf(d.Find(c.path), c.port)
		if b.Failed || b.Modport != c.modport || len(b.Elements) == 0 || b.Elements[0].Interface.Path() != c.first {
			t.Errorf("%s: failed %v, modport %q, elements %q", c.path, b.Failed, b.Modport, elementsOf(b))
		}
	}
}

// Where both the port and its connection name a modport, they must be the
// same one (LRM 25.5). The port stays bound, with the one it declares.
func TestConflictingModports(t *testing.T) {
	const src = `interface bus_if; logic v; modport mi (input v); modport mo (output v); endinterface
module one (bus_if.mi p); endmodule
module many (bus_if.mi p [1:0]); endmodule
module generic_one (interface.mi p); endmodule
module top;
  bus_if x ();
  bus_if arr [1:0] ();
  %s
endmodule`
	for _, conn := range []string{"one u (.p(x.mo));", "many u (.p(arr.mo));", "generic_one u (.p(x.mo));", "one u (.p(arr[1].mo));"} {
		d, ds := elaborate(t, fmt.Sprintf(src, conn), Options{Tops: []string{"top"}})
		if len(ds) != 1 || ds[0].Code != diag.CodeInterfacePortMismatch || !strings.Contains(ds[0].Message, `declared with modport "mi", but is connected with "mo"`) {
			t.Errorf("%s: %v", conn, ds)
			continue
		}
		b := portOf(d.Find("top.u"), "p")
		if b.Failed || b.Modport != "mi" || b.Interface == nil && len(b.Elements) != 2 {
			t.Errorf("%s: failed %v, modport %q", conn, b.Failed, b.Modport)
		}
	}
	for _, conn := range []string{"one u (.p(x.mi));", "many u (.p(arr.mi));", "one u (.p(x));"} {
		mustElab(t, fmt.Sprintf(src, conn), Options{Tops: []string{"top"}})
	}
	// A modport that does not exist is that error alone.
	_, ds := elaborate(t, fmt.Sprintf(src, "one u (.p(x.nope));"), Options{Tops: []string{"top"}})
	if len(ds) != 1 || !strings.Contains(ds[0].Message, `has no modport "nope"`) {
		t.Errorf("no such modport: %v", ds)
	}
}

// An interface port cannot be left unconnected (LRM 23.3.3.4), and nothing
// connects a top's: one error at the top names its interface ports, and what
// is connected to them below is not reported again.
func TestTopInterfacePorts(t *testing.T) {
	const lib = "interface bus; logic x; modport m(output x); endinterface\n" +
		"module leaf(bus.m b); endmodule\nmodule row(bus.m r [1:0]); endmodule\n"
	cases := []struct{ name, src, want, msg string }{
		{"one port passed down", "module top(bus.m a, input logic c); leaf u(.b(a)); endmodule", diag.CodeInterfacePortMismatch,
			`top-level module "top" has the interface port "a", which nothing connects (LRM 23.3.3.4)`},
		{"array port passed down", "module top(bus.m a [1:0]); row u(.r(a)); leaf v(.b(a[0])); endmodule", diag.CodeInterfacePortMismatch,
			`has the interface port "a"`},
		{"several, unused", "module top(bus a, input logic c, bus.m z); endmodule", diag.CodeInterfacePortMismatch,
			`top-level module "top" has the interface ports "a", "z", which nothing connects`},
		{"none", "module top(input logic c); bus i(); leaf u(.b(i)); endmodule", "", ""},
	}
	for _, c := range cases {
		_, ds := elaborate(t, lib+c.src, Options{Tops: []string{"top"}})
		if got := codesOf(ds); got != c.want {
			t.Errorf("%s: got [%s], want [%s]\n%v", c.name, got, c.want, ds)
			continue
		}
		if c.msg != "" && (!strings.Contains(ds[0].Message, c.msg) || ds[0].Range.Line != 3) {
			t.Errorf("%s: %v, want it on line 4 and to contain %q", c.name, ds[0], c.msg)
		}
	}
}
