// lrm: 5.8
// expect: error
// kind: syntax
// Units are lower case.
`timescale 1ns/1ps
module m;
  initial #3NS;
endmodule
