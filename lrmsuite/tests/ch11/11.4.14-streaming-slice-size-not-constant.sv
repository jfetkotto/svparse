// lrm: 11.4.14
// expect: error
// kind: semantic
module m;
  logic [7:0] a, w;
  int n;
  initial w = {<< n {a}};
endmodule
