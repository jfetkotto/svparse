// lrm: 6.20.1 6.20.4
// expect: error
// kind: semantic
// error-line: 5
module m #(localparam type T = int, U) ();
  T x;
  U y;
endmodule
