// lrm: 25.3 6.5 11.5.3
// expect: pass
// The index is the W of the interface connected, not its default.
interface bus #(parameter int W = 0);
endinterface
module m (bus p, output logic [3:0] e);
  assign e[0] = 1;
  assign e[p.W] = 1;
endmodule
module top (output logic [3:0] a);
  bus #(.W(2)) b ();
  m u (.p(b), .e(a));
endmodule
