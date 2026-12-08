package elab

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/diag"
)

const sizedBus = `
interface bus #(parameter int IW = 1) ();
  typedef logic [IW-1:0] id_t;
  logic [IW-1:0] id;
  modport mo (input id);
endinterface
module sink4 (input logic [3:0] id); endmodule
module sink #(parameter int N = 0) (); endmodule
`

// A member read through an interface has the width the instance there gives
// it, through a port, an array of them, a local instance or ports passed down.
func TestInterfaceMemberWidths(t *testing.T) {
	d, ds := elaborate(t, sizedBus+`
module inner (bus b);
  sink4 u (.id(b.id));
endmodule
module core (bus.mo b, bus.mo arr [1:0]);
  sink4 u_b (.id(b.id));
  for (genvar m = 0; m < 2; m++) begin : g
    sink4 u_a (.id(arr[m].id));
  end
  inner u_in (.b(b));
endmodule
module top;
  bus #(.IW(4)) one ();
  bus #(.IW(4)) many [1:0] ();
  core u_core (.b(one), .arr(many));
  bus #(.IW(4)) here ();
  sink4 u_here (.id(here.id));
  bus #(.IW(3)) narrow ();
  sink4 u_narrow (.id(narrow.id));
endmodule`, Options{})
	if len(ds) != 1 || !strings.Contains(ds[0].Message, "4 bits but is connected to 3 bits") {
		t.Errorf("%v", ds)
	}
	if d == nil {
		t.Fatal("no design")
	}
}

// Parameters, types and generate loops computed from a member have the same
// width, though they are worked out before the ports are bound.
func TestParametersFromInterfaceMembers(t *testing.T) {
	const src = sizedBus + `
module core (bus b, bus arr [1:0], bus other);
  localparam int W = $bits(b.id);
  localparam int WA = $bits(arr[1].id);
  localparam int WO = $bits(other.id);
  typedef b.id_t mine_t;
  mine_t v;
  localparam int WT = $bits(v);
  logic [W-1:0] c;
  sink4 u_c (.id(c));
  sink #(.N($bits(b.id))) u_n ();
  for (genvar i = 0; i < $bits(b.id); i++) begin : g
    localparam int WG = $bits(b.id);
  end
endmodule
module body #(parameter int P = 2) ();
  bus #(.IW(P)) h ();
  localparam int HW = $bits(h.id);
  typedef h.id_t h_t;
  h_t v;
  localparam int HT = $bits(v);
  if (P > 0) begin : g
    localparam int GW = $bits(h.id);
    bus #(.IW(P + 1)) nested ();
    localparam int IW1 = $bits(nested.id);
  end
endmodule
module top;
  bus #(.IW(4)) x ();
  bus #(.IW(4)) many [1:0] ();
  bus #(.IW(7)) y ();
  core u_named (.b(x), .arr(many), .other(y));
  core u_pos (y, many, x);
  bus #(.IW(4)) b (); bus arr [1:0] (); bus #(.IW(5)) other ();
  core u_wild (.*);
  core u_implicit (.b, .arr(many), .other);
  body #(.P(6)) u_body ();
endmodule`
	d, ds := elaborate(t, src, Options{Tops: []string{"top"}})
	// u_pos connects y, 7 bits, to b: its c is 7 bits wide.
	for _, got := range ds {
		if got.Code != diag.CodePortWidthMismatch {
			t.Errorf("%v", got)
		}
	}
	i32 := func(n int) string { return "32'sh0000000" + string(rune('0'+n)) }
	for _, c := range []struct {
		path, name string
		want       int
	}{
		{"top.u_named", "W", 4}, {"top.u_named", "WA", 4}, {"top.u_named", "WO", 7}, {"top.u_named", "WT", 4},
		{"top.u_named.u_n", "N", 4}, {"top.u_named.g[3]", "WG", 4},
		{"top.u_pos", "W", 7}, {"top.u_pos", "WO", 4}, {"top.u_pos", "WT", 7},
		{"top.u_wild", "W", 4}, {"top.u_wild", "WA", 1}, {"top.u_wild", "WO", 5},
		{"top.u_implicit", "W", 4}, {"top.u_implicit", "WO", 5},
		{"top.u_body", "HW", 6}, {"top.u_body", "HT", 6},
		{"top.u_body.g", "GW", 6}, {"top.u_body.g", "IW1", 7},
	} {
		n := d.Find(c.path)
		if n == nil {
			t.Errorf("%s: no node", c.path)
			continue
		}
		if got := paramStr(n, c.name); got != i32(c.want) {
			t.Errorf("%s.%s = %s, want %d", c.path, c.name, got, c.want)
		}
	}
}

// An interface parameter with no default has a value when read through a port.
func TestInterfaceParameterWithoutDefault(t *testing.T) {
	mustElab(t, `
interface nodef #(parameter int N) (); logic [N-1:0] v; endinterface
module core (nodef p); localparam int W = $bits(p.v); logic [W-1:0] c; assign c = p.v; endmodule
module top; nodef #(.N(3)) x (); core u (.p(x)); endmodule`, Options{Tops: []string{"top"}})
}

// Two instances of one module that differ only in the interface connected are
// checked each in its own right.
func TestSpecialisationIncludesInterfaces(t *testing.T) {
	d := mustElab(t, sizedBus+`
module core (bus b); endmodule
module top;
  bus #(.IW(4)) x ();
  bus #(.IW(5)) y ();
  core a (.b(x));
  core b (.b(y));
  core c (.b(x));
endmodule`, Options{Tops: []string{"top"}})
	key := func(p string) string { return d.Find(p).SpecializationKey() }
	if key("top.a") == key("top.b") {
		t.Error("instances with different interfaces share a key")
	}
	if key("top.a") != key("top.c") {
		t.Error("instances with the same interface have different keys")
	}
}

// A parameter that depends on itself through an interface instance must end.
func TestInterfaceParameterCycle(t *testing.T) {
	_, ds := elaborate(t, `
interface bus #(parameter int IW = 1) (); logic [IW-1:0] id; endinterface
module top;
  localparam int W = $bits(h.id);
  bus #(.IW(W)) h ();
endmodule`, Options{Tops: []string{"top"}})
	_ = ds // what is reported matters less than that it returns
}

// An interface that computes a parameter from an instance of itself would be
// looked into without end.
func TestSelfInstantiatingInterface(t *testing.T) {
	for _, src := range []string{
		`interface i; i h (); localparam int W = $bits(h.v); logic v; endinterface
module top; i x (); endmodule`,
		`interface a; b h (); localparam int W = $bits(h.v); logic [1:0] v; endinterface
interface b; a h (); localparam int W = $bits(h.v); logic v; endinterface
module top; a x (); endmodule`,
		`module top; bus #($bits(g.v)) h (); bus #($bits(h.v)) g (); localparam int W = $bits(h.v); endmodule
interface bus #(parameter int N = 1); logic [N-1:0] v; endinterface`,
		// Many instances of itself, which would fan out.
		"interface i; i a (), b (), c (), d (), e (), f (), g (), h (); localparam int W = $bits(a.v) + $bits(b.v) + $bits(c.v) + $bits(d.v) + $bits(e.v) + $bits(f.v) + $bits(g.v) + $bits(h.v); logic v; endinterface\nmodule top; i x (); endmodule",
	} {
		elaborate(t, src, Options{Tops: []string{"top"}, MaxDepth: 4, MaxInstances: 100}) // it returns
	}
}

// "typedef b[0].id_t t;" takes the type of an element of an array of
// interfaces, a port's or an instance's (LRM 6.18).
func TestTypedefFromInterfaceArrayElement(t *testing.T) {
	d := mustElab(t, sizedBus+`
module core (bus b [1:0]);
  typedef b[0].id_t t;
  localparam int W = $bits(t);
endmodule
module top;
  bus #(.IW(4)) x [1:0] ();
  core u (.b(x));
  typedef x[1].id_t t;
  localparam int W = $bits(t);
endmodule`, Options{Tops: []string{"top"}})
	for _, p := range []string{"top", "top.u"} {
		if got := paramStr(d.Find(p), "W"); got != "32'sh00000004" {
			t.Errorf("%s: W = %s, want 4", p, got)
		}
	}
	for name, src := range map[string]string{
		"none selected":  "module core (bus b [1:0]); typedef b.id_t t; localparam int W = $bits(t); endmodule module top; bus x [1:0] (); core u (.b(x)); endmodule",
		"not an array":   "module core (bus b); typedef b[0].id_t t; localparam int W = $bits(t); endmodule module top; bus x (); core u (.b(x)); endmodule",
		"too many given": "module top; bus x [1:0] (); typedef x[0][0].id_t t; localparam int W = $bits(t); endmodule",
	} {
		_, ds := elaborate(t, sizedBus+src, Options{Tops: []string{"top"}})
		if len(ds) == 0 || !strings.Contains(ds[0].Message, "array dimensions") {
			t.Errorf("%s: %v", name, ds)
		}
	}
}
