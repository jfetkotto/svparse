// lrm: 11.5.1
// expect: error
// kind: semantic
module m;
  logic [7:0] a, b, r;
  initial r = (a + b)[0];
endmodule
