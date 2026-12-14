
module top;
    logic clk1, clk2, a, b, c, d;
    sequence sc2; @(posedge clk2) a ##1 b; endsequence

    a1: assert property (@(posedge clk1) (a ##1 @(posedge clk2) b) ##2 c);
    a2: assert property (@(posedge clk1) (a ##1 @(posedge clk2) b) ##1 c[*0:1]);
    a3: assert property (@(posedge clk1) a ##1 sc2 ##[1:2] c);

    a4: assert property (@(posedge clk1) (a ##1 @(posedge clk2) b) ##1 c);
    a5: assert property (@(posedge clk1) a ##1 @(posedge clk2) b ##1 @(posedge clk1) c ##2 d);
    a6: assert property (@(posedge clk1) a ##1 @(posedge clk1) b ##2 c);
    a7: assert property (@(posedge clk1) a ##1 (@(posedge clk2) b ##1 @(posedge clk1) c) ##2 d);
    a8: assert property (@(posedge clk1) a ##2 (@(posedge clk1) b ##1 @(posedge clk2) c));
    a9: assert property (@(posedge clk1) a ##1 (@(posedge clk2) b ##1 @(posedge clk1) c) ##[1:2] d);
endmodule
