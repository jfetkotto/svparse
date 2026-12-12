// lrm: 6.24.2
// expect: error
// kind: semantic
// error-line: 7
module m;
  int i;
  initial void'($cast(i));
endmodule
