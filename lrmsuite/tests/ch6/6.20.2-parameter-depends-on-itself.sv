// lrm: 6.20.2
// expect: error
// kind: semantic
module m;
  parameter A = B;
  parameter B = A;
endmodule
