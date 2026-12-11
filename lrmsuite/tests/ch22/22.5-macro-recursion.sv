// lrm: 22.5.1
// expect: error
// kind: syntax
`define A `A
module m;
  int n = `A;
endmodule
