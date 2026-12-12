// lrm: 7.8.5
// expect: error
// kind: semantic
// error-line: 7
// A real or shortreal is an illegal index type.
module m;
  int a [real];
endmodule
