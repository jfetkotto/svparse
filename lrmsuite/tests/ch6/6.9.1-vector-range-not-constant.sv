// lrm: 6.9.1 11.2.1
// expect: error
// kind: semantic
module m;
  int n = 3;
  logic [n:0] v;
endmodule
