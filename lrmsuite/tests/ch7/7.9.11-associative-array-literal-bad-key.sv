// lrm: 7.9.11
// expect: error
// kind: semantic
// error-line: 6
module m;
  int a [string] = '{1: 1};
endmodule
