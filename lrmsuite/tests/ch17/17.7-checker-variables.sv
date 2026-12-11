// lrm: 17.7 17.7.1 17.7.2 17.7.3
// expect: pass
checker c (logic clk, a);
  bit [3:0] cnt = 0;
  rand bit r;
  always_ff @(posedge clk) cnt <= cnt + 1;
  assume property (@(posedge clk) r == a);
  let both(x, y) = x & y;
endchecker
