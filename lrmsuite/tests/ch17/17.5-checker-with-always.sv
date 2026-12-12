// lrm: 17.5
// expect: pass
checker c (logic clk, a, b);
  always_comb assert (a || b);
  always_latch if (a) assert (b);
  always_ff @(posedge clk) assert (a);
  initial assert (a);
  final $display("done");
endchecker
