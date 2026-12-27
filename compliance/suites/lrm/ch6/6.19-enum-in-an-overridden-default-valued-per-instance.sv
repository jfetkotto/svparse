// lrm: 6.19 23.10
// expect: pass
// The values are those of the instance. With the defaults B would repeat A.
module m #(int n = 1, type T = enum {A = n, B = 1}) ();
  T x;
  if (A != 2) $error("A = %0d", A);
endmodule
module top;
  m #(2, int) u ();
endmodule
