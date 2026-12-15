
module top;
    logic clk1, clk2, a, b, c;
    sequence mc; @(posedge clk1) a ##1 @(posedge clk2) b; endsequence
    sequence sc; @(posedge clk2) b; endsequence
    sequence mv; int v; (a ##1 @(posedge clk2) b, v = c); endsequence

    a1: assert property (@(posedge clk1) (a ##1 @(posedge clk2) b)[*2]);
    a2: assert property (@(posedge clk1) first_match(a ##1 @(posedge clk2) b));
    a3: assert property (@(posedge clk1) mc[+]);

    a4: assert property (@(posedge clk1) a ##1 sc[*2]);
    a5: assert property (@(posedge clk1) first_match(a ##1 b) ##1 @(posedge clk2) c);
    a6: assert property (@(posedge clk1) mv);
endmodule
