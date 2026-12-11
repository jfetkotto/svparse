// lrm: 10.6.2
// expect: error
// kind: semantic
module m;
  logic a, b;
  initial force a + b = 1;
endmodule
