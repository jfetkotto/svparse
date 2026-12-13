package elab

import (
	"fmt"
	"testing"
)

// An interface's parameters are read through a port or an instance name, with
// the values of the instance there (LRM 25.10).
func TestInterfaceParameterReads(t *testing.T) {
	d := mustElab(t, `
interface ifx #(parameter int W = 1) (); endinterface
module leaf #(parameter int N = 0) (); endmodule
module core (ifx p, ifx pa [2]);
  localparam int PW = p.W;
  localparam int AW = pa[1].W;
  ifx #(.W(p.W)) loc ();
  localparam int LW = loc.W;
  leaf #(.N(p.W)) u ();
  if (p.W == 5) begin : g_direct end
  for (genvar i = 0; i < 2; i++) begin : g
    if (pa[i].W == 6) begin : yes end
  end
endmodule
module top;
  ifx #(.W(5)) a ();
  ifx #(.W(6)) b [2] ();
  localparam int IW = a.W;
  localparam int EW = b[1].W;
  localparam int S = a.W + b[0].W;
  core c (.p(a), .pa(b));
endmodule`, Options{Tops: []string{"top"}})
	for path, want := range map[string]map[string]string{
		"top":     {"IW": "32'sh00000005", "EW": "32'sh00000006", "S": "32'sh0000000b"},
		"top.c":   {"PW": "32'sh00000005", "AW": "32'sh00000006", "LW": "32'sh00000005"},
		"top.c.u": {"N": "32'sh00000005"},
	} {
		for name, v := range want {
			if got := paramStr(d.Find(path), name); got != v {
				t.Errorf("%s: %s = %s, want %s", path, name, got, v)
			}
		}
	}
	for _, path := range []string{"top.c.g_direct", "top.c.g[0].yes", "top.c.g[1].yes"} {
		if d.Find(path) == nil {
			t.Errorf("%s was not generated", path)
		}
	}
}

// A parameter, type parameter or typedef of an interface, or of an interface
// nested in it, is read through a port with the values of the instance there
// (LRM 25.3, 6.18).
func TestNestedInterfaceReadsThroughAPort(t *testing.T) {
	d := mustElab(t, `
interface inner #(parameter int W = 1, parameter type U = logic [W-1:0]) (); logic [W-1:0] s; typedef logic [W:0] u_t; endinterface
interface outer #(parameter int N = 4, parameter type T = logic [N-1:0]) ();
  typedef logic [N+1:0] t_t;
  inner #(.W(N)) i ();
  inner #(.W(N+1)) arr [2] ();
endinterface
module us (outer p, outer pa [2]);
  typedef p.T x_t;
  localparam int W = p.i.W;
  localparam int AW = p.arr[1].W;
  localparam int PAW = pa[1].i.W;
  localparam int XB = $bits(x_t);
  localparam int TB = $bits(p.T);
  localparam int TTB = $bits(p.t_t);
  localparam int UB = $bits(p.i.U);
  localparam int UTB = $bits(p.i.u_t);
  localparam int SB = $bits(p.i.s);
  if (p.i.W == 7) begin : seven end
endmodule
module top;
  outer #(.N(7)) a ();
  outer #(.N(3)) b [2] ();
  us u (.p(a), .pa(b));
  us v (.p(b[0]), .pa(b));
endmodule`, Options{Tops: []string{"top"}})
	for path, want := range map[string]map[string]int{
		"top.u": {"W": 7, "AW": 8, "PAW": 3, "XB": 7, "TB": 7, "TTB": 9, "UB": 7, "UTB": 8, "SB": 7},
		"top.v": {"W": 3, "AW": 4, "PAW": 3, "XB": 3, "TB": 3, "TTB": 5, "UB": 3, "UTB": 4, "SB": 3},
	} {
		for name, v := range want {
			if got, w := paramStr(d.Find(path), name), fmt.Sprintf("32'sh%08x", v); got != w {
				t.Errorf("%s: %s = %s, want %s", path, name, got, w)
			}
		}
	}
	if d.Find("top.u.seven") == nil || d.Find("top.v.seven") != nil {
		t.Error("the generate condition did not follow the instance behind the port")
	}
}

// Instances connected to interfaces with equal parameters are not shared when a
// defparam makes their nested interfaces differ (LRM 23.10.1).
func TestDefparamInANestedInterfaceIsNotShared(t *testing.T) {
	d := mustElab(t, `
interface inner #(parameter int W = 1) (); endinterface
interface outer (); inner i (); endinterface
module leaf #(parameter int N = 0) (); endmodule
module us (outer p);
  leaf #(.N(p.i.W)) l ();
  if (p.i.W == 3) begin : three end
endmodule
module top;
  outer a (); outer b ();
  defparam b.i.W = 3;
  us u (.p(a)); us v (.p(b)); us w (.p(a));
endmodule`, Options{Tops: []string{"top"}})
	for path, v := range map[string]int{"top.u": 1, "top.v": 3, "top.w": 1} {
		if got, w := paramStr(d.Find(path+".l"), "N"), fmt.Sprintf("32'sh%08x", v); got != w {
			t.Errorf("%s.l: N = %s, want %s", path, got, w)
		}
		if got := d.Find(path+".three") != nil; got != (v == 3) {
			t.Errorf("%s: block three generated = %v", path, got)
		}
	}
}

// An edit to a nested interface's definition alone reaches the modules that
// read it through a port.
func TestIncrementalElaborationSeesANestedInterfaceEdit(t *testing.T) {
	ed := newEditor(map[string]string{
		"inner.sv": "interface inner #(parameter int W = 1) (); endinterface",
		"outer.sv": "interface outer (); inner i (); endinterface",
		"us.sv":    "module leaf #(parameter int N = 0) (); endmodule module us (outer p); leaf #(.N(p.i.W)) l (); endmodule",
		"top.sv":   "module top; outer a (); us u (.p(a)); endmodule",
	})
	opts := Options{Tops: []string{"top"}}
	ed.elaborate(opts)
	ed.srcs["inner.sv"] = "interface inner #(parameter int W = 5) (); endinterface"
	inc, ids, scr, sds := ed.elaborate(opts)
	if a, b := Dump(inc, ids), Dump(scr, sds); a != b {
		t.Fatalf("incremental elaboration differs from scratch:\n%s", firstDifference(b, a))
	}
	if got := paramStr(inc.Find("top.u.l"), "N"); got != "32'sh00000005" {
		t.Errorf("N = %s after the edit, want 5", got)
	}
}

// Modules connected to interfaces whose nested interfaces differ are different
// specializations: what is checked for one says nothing about the other.
func TestNestedInterfacesAreInTheSpecializationKey(t *testing.T) {
	d := mustElab(t, `
interface inner #(parameter int W = 4) (); endinterface
interface outer (); inner i (); endinterface
module us (outer p); endmodule
module top;
  outer a (); outer b ();
  defparam b.i.W = 6;
  us u (.p(a)); us v (.p(b)); us w (.p(a));
endmodule`, Options{Tops: []string{"top"}})
	key := func(path string) string { return d.Find(path).SpecializationKey() }
	if key("top.u") == key("top.v") {
		t.Error("u and v share a key though b.i.W differs")
	}
	if key("top.u") != key("top.w") {
		t.Error("u and w have different keys though both are connected to a")
	}
}

// A parameter or signal of a generate block of an interface is read through a
// port from the block the instance there generated (LRM 23.6, A.8.4).
func TestInterfaceGenerateBlockReadsThroughAPort(t *testing.T) {
	d := mustElab(t, `
interface inner #(parameter int W = 1) (); endinterface
interface outer #(parameter int N = 1) ();
  if (N > 4) begin : g
    localparam int G = N * 2;
    logic [N-1:0] s;
    inner #(.W(N)) i ();
    if (N > 1) begin : h localparam int H = N + 1; end
  end else begin : g
    localparam int G = 99;
  end
  for (genvar k = 0; k < 2; k++) begin : f localparam int F = N + k; end
endinterface
module us (outer p);
  localparam int G = p.g.G;
  localparam int F = p.f[1].F;
endmodule
module wide (outer p);
  localparam int H = p.g.h.H;
  localparam int IW = p.g.i.W;
  localparam int SB = $bits(p.g.s);
endmodule
module top;
  outer #(.N(7)) a (); outer #(.N(3)) b ();
  us u (.p(a)); us v (.p(b)); wide w (.p(a));
endmodule`, Options{Tops: []string{"top"}})
	for path, want := range map[string]map[string]int{
		"top.u": {"G": 14, "F": 8},
		"top.v": {"G": 99, "F": 4},
		"top.w": {"H": 8, "IW": 7, "SB": 7},
	} {
		for name, v := range want {
			if got, w := paramStr(d.Find(path), name), fmt.Sprintf("32'sh%08x", v); got != w {
				t.Errorf("%s: %s = %s, want %s", path, name, got, w)
			}
		}
	}
}

// A defparam into a generate block of an interface keeps the modules connected
// to it apart from those connected to one like it (LRM 23.10.1).
func TestDefparamInAnInterfaceBlockIsNotShared(t *testing.T) {
	d := mustElab(t, `
interface inner #(parameter int W = 1) (); endinterface
interface outer (); if (1) begin : g inner i (); end endinterface
module leaf #(parameter int N = 0) (); endmodule
module us (outer p); leaf #(.N(p.g.i.W)) l (); endmodule
module top;
  outer a (); outer b ();
  defparam b.g.i.W = 3;
  us u (.p(a)); us v (.p(b)); us w (.p(a));
endmodule`, Options{Tops: []string{"top"}})
	for path, v := range map[string]int{"top.u": 1, "top.v": 3, "top.w": 1} {
		if got, w := paramStr(d.Find(path+".l"), "N"), fmt.Sprintf("32'sh%08x", v); got != w {
			t.Errorf("%s.l: N = %s, want %s", path, got, w)
		}
	}
	if d.Find("top.u").SpecializationKey() == d.Find("top.v").SpecializationKey() {
		t.Error("u and v share a key though b.g.i.W differs")
	}
}

// A generic "interface p" port reaches whatever is connected to it: its
// parameters, types and members are that interface's (LRM 25.3.3).
func TestGenericInterfacePortReads(t *testing.T) {
	d := mustElab(t, `
interface inner #(parameter int W = 1) (); endinterface
interface ifx #(parameter int N = 7, parameter type T = logic [N-1:0]) ();
  logic [N-1:0] s;
  inner #(.W(N)) i ();
  if (1) begin : g localparam int G = N * 2; end
endinterface
interface ify (); localparam int N = 3; typedef logic [2:0] T; logic [2:0] s;
  inner #(.W(N)) i (); if (1) begin : g localparam int G = 1; end
endinterface
module leaf #(parameter int N = 0) (); endmodule
module us (interface p);
  typedef p.T x_t;
  leaf #(.N(p.N)) n ();
  leaf #(.N(p.i.W)) w ();
  leaf #(.N(p.g.G)) g ();
  leaf #(.N($bits(x_t))) t ();
  leaf #(.N($bits(p.s))) s ();
endmodule
module top;
  ifx a (); ify b ();
  us u (.p(a)); us v (.p(b)); us x (.p(a));
endmodule`, Options{Tops: []string{"top"}})
	for path, want := range map[string]map[string]int{
		"top.u": {"n": 7, "w": 7, "g": 14, "t": 7, "s": 7},
		"top.v": {"n": 3, "w": 3, "g": 1, "t": 3, "s": 3},
		"top.x": {"n": 7, "w": 7, "g": 14, "t": 7, "s": 7},
	} {
		for name, v := range want {
			if got, w := paramStr(d.Find(path+"."+name), "N"), fmt.Sprintf("32'sh%08x", v); got != w {
				t.Errorf("%s.%s: N = %s, want %s", path, name, got, w)
			}
		}
	}
}
