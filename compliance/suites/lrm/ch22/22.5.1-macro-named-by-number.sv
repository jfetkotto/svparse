// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 7
// A text macro identifier is an identifier, which 4 is not.
`define USE(x) `x
module top; int n = `USE(4); endmodule
