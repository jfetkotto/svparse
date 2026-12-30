// lrm: 6.5 9.2.2.1
// expect: pass
// Any number of procedural assignments may write a variable.
module top(input logic clk);
  int v;
  function automatic void g(input int a); v = a; endfunction
  initial g(0);
  always @(posedge clk) g(1);
endmodule
