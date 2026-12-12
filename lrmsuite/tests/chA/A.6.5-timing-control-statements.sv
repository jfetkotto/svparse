// lrm: A.6.5
// expect: pass
// Delay, event and repeat controls, wait, wait fork, event triggers and
// disable.
module m;
  int a, b;
  logic clk;
  event e;
  initial begin
    a = #1 b; a <= @(posedge clk) b; a = repeat (2) @(clk) b;
    #1; #1 a = 1; @(posedge clk); @(clk or a); @(*); wait (a); wait (a) b = 1;
    -> e; ->> e;
    disable fork; wait fork;
  end
endmodule
