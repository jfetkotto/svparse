// lrm: 6.18
// expect: error
// kind: semantic
// error-line: 6 7
module m;
  localparam type A = B;
  localparam type B = A;
endmodule
