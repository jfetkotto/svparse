// lrm: 17.3
// expect: error
// kind: semantic
checker c (logic a); endchecker
module m (input logic a);
  c u (.nosuch(a));
endmodule
