// lrm: 5.8
// expect: error
// kind: syntax
// The unit follows the number "without a space".
`timescale 1ns/1ps
module m;
  initial #40 ps;
endmodule
