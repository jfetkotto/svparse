// lrm: 23.10.4
// expect: error
// kind: semantic
module m;
  parameter int A = B + 1;
  parameter int B = A + 1;
endmodule
