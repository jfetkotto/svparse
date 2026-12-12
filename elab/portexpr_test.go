package elab

import "testing"

// Legal port expressions, extern modules and primitives elaborate without complaint.
func TestPortExpressionsExternsAndPrimitivesElaborate(t *testing.T) {
	src := `
primitive my_udp (output o, input a, b);
  table
    0 0 : 0;
    1 1 : 1;
  endtable
endprimitive

module old (a, b);
  input a;
  output reg [1:0] b = 0;
  always @* b = {a, a};
endmodule

module expr (.p(x), {c, d}, e[3:0], .nc());
  input x, c, d;
  input [7:0] e;
  wire y = x & c & d & e[0];
endmodule

extern module ext #(parameter W = 4) (input logic [W-1:0] i, output logic [W-1:0] q);
module ext (.*);
  assign q = i;
endmodule

interface bus;
  logic v;
  extern forkjoin task go_();
endinterface

module sub (bus p);
  task p.go_();
    p.v = 1;
  endtask
endmodule

typedef int word_t;

module top;
  wire a_, o, b_;
  wire [1:0] q;
  wire [3:0] i4, q4;
  wire [7:0] e8;
  tri1 scalared signed [3:0] t;
  $unit::word_t w;
  import "DPI-C" c_name = function void f();
  old u0 (a_, q);
  expr u1 (a_, {a_, b_}, e8[3:0], );
  expr u2 (.p(imp_net), .nc());
  ext #(.W(4)) u3 (.i(i4), .q(q4));
  my_udp (o, a_, b_);
  my_udp #5 g2 (o, a_, b_);
  bus b0 ();
  sub s0 (b0);
  initial begin
    f();
    w = 1;
  end
endmodule
`
	if _, ds := elaborate(t, src, Options{Tops: []string{"top"}}); len(ds) != 0 {
		t.Errorf("diagnostics: %v", ds)
	}
}

func TestOnlyPrimitiveInstancesNeedNoName(t *testing.T) {
	_, ds := elaborate(t, "module sub(input a); endmodule\nmodule top; wire x; sub (x); sub #5 u(x); endmodule", Options{})
	if len(ds) != 2 {
		t.Errorf("diagnostics: %v", ds)
	}
}
