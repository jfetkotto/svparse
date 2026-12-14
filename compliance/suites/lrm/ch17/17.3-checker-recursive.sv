// lrm: 17.3
// expect: error
// kind: semantic
// error-line: 6
checker c (logic a);
  c u (a);
endchecker
module top; c u(1'b0); endmodule
