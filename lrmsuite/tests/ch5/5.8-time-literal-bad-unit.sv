// lrm: 5.8
// expect: error
// kind: syntax
// error-line: 7
`timescale 1ns/1ps
module m;
  initial #3hr;
endmodule
