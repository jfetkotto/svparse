package elab

import (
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
		{"modport on array", "many u (.b(bus.mi));", diag.CodeInterfacePortMismatch, "a modport cannot be selected"},
		{"port element out of range", "bad_use u (.b(bus));", diag.CodeInterfacePortMismatch, "index 7 is outside b[3:0]"},
		{"no knock-on below", "relay u (.r(half));", diag.CodeInterfacePortMismatch, "but half is [2]"},
		{"fine", "many u (.b(bus));", "", ""},
	}
	for _, c := range cases {
		src := ifacePortArraySrc + "module bad_use (bus_if.mi b [3:0]); leaf l (.b(b[7])); endmodule\n" +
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
