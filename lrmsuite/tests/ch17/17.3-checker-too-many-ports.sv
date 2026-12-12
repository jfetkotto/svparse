// lrm: 17.3
// expect: error
// kind: semantic
// error-line: 7
checker c (logic a); endchecker
module m (input logic a, b);
  c u (a, b);
endmodule
