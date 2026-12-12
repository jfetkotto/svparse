// lrm: 4.4.2.8
// expect: pass
// A nonblocking assignment made by program code updates in the Re-NBA region.
program p (input logic clk);
  logic q;
  initial @(posedge clk) q <= 1;
endprogram
