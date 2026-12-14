// lrm: 22.5.1
// expect: error
// kind: syntax
// error-line: 7
`define A `A
module m;
  int n = `A;
endmodule
