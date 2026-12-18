// lrm: 10.9.1
// expect: error
// kind: syntax
// error-line: 6
module m;
  int a [3] = '{1, 2{2}};
endmodule
