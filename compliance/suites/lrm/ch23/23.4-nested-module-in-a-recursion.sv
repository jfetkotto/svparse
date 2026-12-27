// lrm: 23.4 27.5
// expect: pass
// The outer instance is the nearest one, so the recursion through the nested
// module ends.
module outer #(parameter int N = 3, parameter int E = 3) ();
  module inner;
    if (N != E) $error("not the nearest outer instance");
    if (N > 1) begin : g
      outer #(.N(N - 1), .E(E - 1)) next ();
    end
  endmodule
  inner u ();
endmodule
module top;
  outer #(4, 4) a ();
endmodule
