// lrm: 6.20.2
// expect: error
// kind: semantic
// error-line: 8
// A parameter is a constant.
module m;
  parameter P = 1;
  initial P = 2;
endmodule
