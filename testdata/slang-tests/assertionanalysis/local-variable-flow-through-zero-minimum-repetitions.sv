
module top(input clk, a, b, c, d, e);
    sequence s1; int v;
        (1, v = 0) ##1 ((a, v = 1) intersect (b, v = 2))[*0:1] ##1 d == v;
    endsequence
    sequence s2; int v;
        (1, v = 0) ##1 ((((a, v = 1) intersect (b, v = 2)) ##1 (c, v = 3)[*0:1])
            intersect d[*1:2]) ##1 e == v;
    endsequence

    sequence s3; int v; (1, v = 0) ##1 (a, v = 1)[*0:1] ##1 d == v; endsequence
    sequence s4; int v;
        (1, v = 0) ##1 ((((a, v = 1) intersect (b, v = 2)) ##1 (c, v = 3))
            intersect d[*1:2]) ##1 e == v;
    endsequence
    sequence s5; int v; (1, v = 0) ##1 ((a, v = 1) or (b, v = 2))[*0:1] ##1 c == v; endsequence

    a1: assert property (@(posedge clk) s1);
    a2: assert property (@(posedge clk) s2);
    a3: assert property (@(posedge clk) s3);
    a4: assert property (@(posedge clk) s4);
    a5: assert property (@(posedge clk) s5);
endmodule
