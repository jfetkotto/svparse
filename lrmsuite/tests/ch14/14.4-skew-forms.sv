// lrm: 14.4
// expect: pass
`timescale 1ns/1ps
module m (input logic clk);
  logic a, b, c, d;
  localparam int T = 2;
  clocking cb @(posedge clk);
    input #1step a;
    input #1 b;
    input #(T) c;
    input #1.5ns d;
  endclocking
endmodule
