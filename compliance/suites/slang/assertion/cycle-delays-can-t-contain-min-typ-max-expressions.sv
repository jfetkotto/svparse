
module top;
    logic clk, a, b;
    default clocking @(posedge clk); endclocking
    a1: assert property (a ##(1:2:3) b);
    a2: assert property (##[(1:2:3):4] b);
    a3: assert property (a ##[1:(2:3:4)] b);
    a4: assert property (a ##[(1:1:1):$] b);
    a5: assert property (a ##(1 + (1:2:3)) b);

    // Legal.
    b1: assert property (a ##(1+1) b);
    b2: assert property (a ##[1:2] b[*(1:2:3)] ##1 b[*1:(2:3:4)]);
endmodule
