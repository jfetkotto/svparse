// lrm: 9.2.2.2
// expect: error
// kind: semantic
// error-line: 7 8
module m;
  logic a, y;
  always_comb y = a;
  initial y = 1'b0;
endmodule
