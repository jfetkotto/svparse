// lrm: 9.2.2.2
// expect: error
// kind: semantic
// error-line: 8
// always_comb has its own sensitivity and no blocking timing control.
module m;
  logic a, y;
  always_comb begin #1 y = a; end
endmodule
