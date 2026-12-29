// lrm: 16.14.6 9.2.2.2 13.4.2
// expect: pass
// The assertion is "not immediately evaluated when reached", so the always does not
// call f.
module top(input logic clk);
  int x;
  function int f(input int a); f = a; endfunction
  always_comb x = f(1);
  always @(posedge clk) assert property (f(2) == 2);
endmodule
