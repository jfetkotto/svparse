// lrm: 27.4 23.4 6.5
// expect: pass
// No iteration, so no instance of inner to drive k.
module outer #(parameter int N = 1) (output logic k);
  assign k = 0;
  module inner;
    assign k = 1;
  endmodule
  for (genvar i = 0; i < N; i++) begin : g
    inner u ();
  end
endmodule
module top (output logic y);
  outer #(0) a (y);
endmodule
