// lrm: 23.4 23.3.1
// expect: pass
// An instantiation in the module itself is one, as for a top-level module (LRM
// 23.3.1).
module top;
  module inner #(parameter int P = 0) ();
    $error("inner is instantiated in the text");
    if (P < 2) begin : g
      inner #(P + 1) u ();
    end
  endmodule
endmodule
