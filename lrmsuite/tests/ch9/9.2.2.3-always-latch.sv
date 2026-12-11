// lrm: 9.2.2.3
// expect: pass
module m;
  logic en, d, q, r;
  always_latch if (en) q = d;
  always_latch begin if (en) r = d; end
endmodule
