// lrm: 14.3 14.4
// expect: pass
module m (input logic clk);
  logic a, b, c;
  clocking cb @(posedge clk);
    default input #1step output #2;
    input a;
    output b;
    inout c;
    input #3 a2 = a;
    output negedge b2 = b;
    input #1 output #2 c2 = c;
    input posedge a3 = a;
    output #0 b3 = b;
  endclocking
  clocking cb2 @(negedge clk); endclocking : cb2
  clocking cb3 @(posedge clk);
    input a, b;
    output c;
  endclocking
endmodule
