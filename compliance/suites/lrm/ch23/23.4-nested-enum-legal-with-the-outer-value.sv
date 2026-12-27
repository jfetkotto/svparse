// lrm: 23.4 6.19
// expect: pass
// With the default of N two members would have one value; no instance has it.
module outer #(parameter int N = 1) ();
  module inner;
    enum {A = N, B = 1} e;
    if (A != 2) $error("the value of the outer instance");
  endmodule
  inner u ();
endmodule
module top;
  outer #(2) a ();
endmodule
