// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 8
// The text of USE holds a usage of USE itself.
`define USE(x) `x(x)
module top;
  int n = `USE(USE);
endmodule
