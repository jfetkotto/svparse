// lrm: A.1.8
// expect: pass
// A checker holds variables, assertions, always_ff and initial blocks.
checker ck (logic clk, a);
  logic v;
  assert property (@(posedge clk) a);
  always_ff @(posedge clk) v <= a;
  initial ;
endchecker
