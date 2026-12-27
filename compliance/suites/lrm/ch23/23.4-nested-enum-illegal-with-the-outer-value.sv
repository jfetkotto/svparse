// lrm: 6.19 23.4
// expect: error
// kind: semantic
// error-line: 8
// The value fits the base type with the default of N, but not in this instance.
module outer #(parameter int N = 1) ();
  module inner;
    enum bit {A = N} e;
  endmodule
  inner u ();
endmodule
module top;
  outer #(2) a ();
endmodule
