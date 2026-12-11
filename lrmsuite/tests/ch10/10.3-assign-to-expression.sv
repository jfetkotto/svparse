// lrm: 10.3
// expect: error
// kind: semantic
module m;
  logic a, b, c;
  assign a + b = c;
endmodule
