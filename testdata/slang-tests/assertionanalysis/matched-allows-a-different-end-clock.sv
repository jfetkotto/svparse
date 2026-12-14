
module m(input logic clk, input logic clk2);
    logic a, b;
    sequence s2; @(posedge clk2) a ##1 b; endsequence
    a1: assert property (@(posedge clk) a ##1 (b && s2.matched));
    a2: assert property (@(posedge clk) a ##1 (b && s2.triggered));
endmodule
