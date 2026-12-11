// lrm: 23.4
// expect: pass
module outer;
  logic x;
  module inner (input logic a);
    logic y;
    always_comb y = a & x;
  endmodule
  inner i (.a(x));
endmodule
