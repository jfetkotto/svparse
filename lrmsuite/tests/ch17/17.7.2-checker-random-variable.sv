// lrm: 17.7.2 17.7
// expect: pass
// A rand checker variable is free, constrained only by assumptions.
checker c (logic clk, a);
  rand bit r;
  m1: assume property (@(posedge clk) r == a);
  a1: assert property (@(posedge clk) r |-> a);
endchecker
