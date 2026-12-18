// lrm: 6.20.1 6.20.4
// expect: error
// kind: semantic
// error-line: 5
module m #(localparam int A = 1, type T) ();
  T x;
  int y = A;
endmodule
