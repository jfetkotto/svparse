// lrm: 15.5.5.3
// expect: error
// kind: semantic
// error-line: 8
module m;
  event a, b;
  bit r;
  initial r = a < b;
endmodule
