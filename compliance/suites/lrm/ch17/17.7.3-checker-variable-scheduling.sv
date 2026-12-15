// lrm: 17.7.3 17.7
// expect: pass
// A checker variable is updated by always_ff in the Re-NBA region, so a
// concurrent assertion reads its value from before the update.
checker c (logic clk, a);
  bit seen = 0;
  always_ff @(posedge clk) seen <= a;
  a1: assert property (@(posedge clk) seen |-> $past(a));
endchecker
