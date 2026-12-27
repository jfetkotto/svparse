// lrm: 6.19 23.10
// expect: error
// kind: semantic
// error-line: 7
// The members are names of each instance, whether or not it overrides the
// parameter whose default they are written in, so the rules hold for them.
module m #(int n = 5, type T = enum {A = n, B = 1}) ();
  T x;
endmodule
module top;
  m #(1, int) u ();
endmodule
