// lrm: 6.20.1
// expect: error
// kind: semantic
// error-line: 6
module m #(int W = 1) ();
  parameter type T;
  T x;
  int y = W;
endmodule
