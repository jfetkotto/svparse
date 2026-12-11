// lrm: 9.2.2.2
// expect: error
// kind: semantic
module m;
  logic a, y;
  always_comb begin wait (a); y = a; end
endmodule
