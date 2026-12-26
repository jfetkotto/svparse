// lrm: 6.19 23.10
// expect: error
// kind: semantic
// error-line: 6
// The base type of the instance is one bit wide, and holds no 3.
module m #(int W = 4, int k = $bits(enum logic [W-1:0] {A = 3, B = 0})) ();
  int x = k;
endmodule
module top;
  m #(1, 5) u ();
endmodule
