// lrm: 17.3
// expect: error
// kind: semantic
checker c (output logic o); endchecker
module m (input logic a, b);
  c u (a & b);
endmodule
