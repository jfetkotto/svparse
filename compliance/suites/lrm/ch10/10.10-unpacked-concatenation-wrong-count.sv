// lrm: 10.10
// expect: error
// kind: semantic
// error-line: 7
module m;
  int a [3];
  initial a = {1, 2};
endmodule
