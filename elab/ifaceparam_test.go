package elab

import "testing"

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
