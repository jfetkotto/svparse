// lrm: 23.4
// expect: pass
module top;
  module inner #(parameter int P = 1) ();
    if (P != 2) $error("the only instance has a value of 2");
  endmodule
  inner #(2) u ();
endmodule
