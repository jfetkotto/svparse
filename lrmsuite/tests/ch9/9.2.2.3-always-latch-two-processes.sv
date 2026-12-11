// lrm: 9.2.2.3
// expect: error
// kind: semantic
module m;
  logic en, d, q;
  always_latch if (en) q = d;
  always_latch if (!en) q = ~d;
endmodule
