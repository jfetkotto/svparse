// lrm: 17.7.1
// expect: pass
checker c (logic clk, a);
  bit v = 0;
  always_ff @(posedge clk) v <= a;
endchecker
