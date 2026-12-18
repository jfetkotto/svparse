// lrm: 11.5.1
// expect: error
// kind: semantic
// error-line: 7
module m;
  logic a, r;
  initial r = a[0];
endmodule
