// lrm: 23.3.3.2
// expect: error
// kind: semantic
// error-line: 8
module sub (inout wire c); endmodule
module top;
  logic y;
  sub u (.c(y));
endmodule
