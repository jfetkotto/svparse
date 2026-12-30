// lrm: 13.4.2 9.2.2.1 6.5
// expect: pass
// Neither an initial nor an always is to be the only one to assign a variable, and
// the assignment in the function is a procedural one for a continuous assignment too.
module top(input logic clk);
  int w, x, y;
  function int f(input int a); f = a; endfunction
  initial x = f(1);
  always @(posedge clk) y = f(2);
  assign w = f(3);
endmodule
