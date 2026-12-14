// lrm: 18.5
// expect: error
// kind: semantic
// error-line: 7
module m;
  int a;
  constraint c { a > 0; }
endmodule
