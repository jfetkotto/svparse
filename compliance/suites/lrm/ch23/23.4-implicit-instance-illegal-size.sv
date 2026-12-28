// lrm: 23.4 7.6
// expect: error
// kind: semantic
// error-line: 12
// The sizes agree with the default of P, but not in the instance.
module top;
  module inner #(parameter int P = 1) ();
    int q [P];
  endmodule
  defparam inner.P = 4;
  int a [1];
  initial a = inner.q;
endmodule
