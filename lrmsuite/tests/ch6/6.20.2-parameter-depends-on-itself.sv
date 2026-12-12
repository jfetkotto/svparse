// lrm: 6.20.2
// expect: error
// kind: semantic
// error-line: 6 7
module m;
  parameter A = B;
  parameter B = A;
endmodule
