
module top;
    logic clk, a, b;
    default clocking @(posedge clk); endclocking

    sequence s1; int x; (a, x += 1) ##1 b; endsequence
    sequence s2; int x; logic [3:0] y; (a, y[1] <<= 1, x = 0, x ^= 1) ##1 b; endsequence
    sequence s3; int x; (a, x = 0, x += 1) ##1 (b, x -= 1); endsequence
    sequence s4; int x = 1; (a, x *= 2) ##1 b; endsequence

    a1: assert property (s1);
    a2: assert property (s2);
    a3: assert property (s3);
    a4: assert property (s4);
endmodule
