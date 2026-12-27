// lrm: 23.4 23.9
// expect: pass
module outer #(parameter int N = 1) ();
  module inner;
    localparam int N = 7;
    if (N != 7) $error("the local name hides the outer one");
  endmodule
  inner u ();
endmodule
module top;
  outer #(2) a ();
endmodule
