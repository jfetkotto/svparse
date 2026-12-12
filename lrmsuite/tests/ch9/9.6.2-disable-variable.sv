// lrm: 9.6.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  int x;
  initial disable x;
endmodule
