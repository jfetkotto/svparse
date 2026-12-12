// lrm: 6.17
// expect: error
// kind: semantic
// error-line: 8
module m;
  event e, f;
  int x;
  initial x = e + f;
endmodule
