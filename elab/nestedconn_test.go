package elab

import "testing"

// boundPaths checks that each port is connected to the instance at the path
// given for it.
func boundPaths(t *testing.T, d *Design, want map[string]string) {
	t.Helper()
	for path, ifc := range want {
		n := d.Find(path)
		if n == nil || len(n.Ports) != 1 || n.Ports[0].Interface == nil {
			t.Errorf("%s: port not connected", path)
			continue
		}
		if got := n.Ports[0].Interface; got != d.Find(ifc) {
			t.Errorf("%s: connected to %s, want the design's %s", path, got.Path(), ifc)
		}
	}
}

// An interface inside another can be connected to an interface port, through a
// port of the outer one or its instance name (LRM 25.3). Copies of a shared
// body are connected to the matching nested instance.
func TestNestedInterfaceConnection(t *testing.T) {
	d := mustElab(t, `
interface inner #(parameter int W = 1) (); logic [W-1:0] s; modport mp (input s); endinterface
interface outer #(parameter int N = 1) (); inner #(.W(N)) i (); inner #(.W(N)) arr [2] (); endinterface
module leaf (inner b); localparam int V = b.W; endmodule
module leafa (inner b [2]); endmodule
module mid (outer p);
  leaf l (.b(p.i));
  leaf m (.b(p.i.mp));
  leaf e (.b(p.arr[1]));
  leafa a (.b(p.arr));
endmodule
module top;
  outer #(.N(3)) x (); outer #(.N(3)) y (); outer #(.N(5)) z ();
  mid u (.p(x)); mid v (.p(y)); mid w (.p(y)); mid q (.p(z));
  leaf direct (.b(z.i));
endmodule`, Options{Tops: []string{"top"}})
	boundPaths(t, d, map[string]string{
		"top.u.l": "top.x.i", "top.v.l": "top.y.i", "top.w.l": "top.y.i", "top.q.l": "top.z.i",
		"top.w.m": "top.y.i", "top.w.e": "top.y.arr[1]", "top.direct": "top.z.i",
	})
	if got := d.Find("top.w.a").Ports[0].Elements; len(got) != 2 || got[0].Interface != d.Find("top.y.arr[0]") || got[1].Interface != d.Find("top.y.arr[1]") {
		t.Errorf("top.w.a is not connected to the elements of top.y.arr")
	}
	checkLinks(t, "nested connection", d)
}

// A body taken over from the elaboration before is connected to the nested
// instances of the new design.
func TestIncrementalElaborationMovesNestedConnections(t *testing.T) {
	ed := newEditor(map[string]string{
		"if.sv":   "interface inner (); endinterface interface outer (); inner i (); endinterface",
		"leaf.sv": "module leaf (inner b); endmodule",
		"mid.sv":  "module mid (outer p); leaf l (.b(p.i)); endmodule",
		"top.sv":  "module top; outer x (); mid u (.p(x)); odd o (); endmodule",
		"odd.sv":  "module odd; endmodule",
	})
	// Editing odd builds top again, and x with it, while u's body is taken over.
	opts := Options{Tops: []string{"top"}}
	before, _, _, _ := ed.elaborate(opts)
	l, oldI := before.Find("top.u.l"), before.Find("top.x.i")
	ed.srcs["odd.sv"] = "module odd; logic zz; endmodule"
	inc, _, _, _ := ed.elaborate(opts)
	if inc.Find("top.x.i") == oldI {
		t.Fatal("x was not built again, so there was nothing to move to")
	}
	if inc.Find("top.u.l") != l {
		t.Fatalf("u's body was not taken over (%d others were), so nothing was moved", inc.taken)
	}
	boundPaths(t, inc, map[string]string{"top.u.l": "top.x.i"})
	checkLinks(t, "incremental", inc)
}
