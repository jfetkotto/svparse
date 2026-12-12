// lrm: 9.2.2.2
// expect: error
// kind: semantic
// error-line: 8
module m;
  logic a, y;
  always_comb y = a;
  assign y = ~a;
endmodule
