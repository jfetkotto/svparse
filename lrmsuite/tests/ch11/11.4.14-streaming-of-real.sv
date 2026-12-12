// lrm: 11.4.14
// expect: error
// kind: semantic
// error-line: 8
module m;
  real r;
  logic [63:0] w;
  initial w = {>> {r}};
endmodule
