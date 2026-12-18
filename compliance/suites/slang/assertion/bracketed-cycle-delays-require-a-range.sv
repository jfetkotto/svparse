
module top(input clk, a, b);
    default clocking @(posedge clk); endclocking
    assert property (a ##[2] b);
    assert property (##[3] b);

    assert property (a ##2 b);
    assert property (a ##[2:2] b ##[*] a ##[+] b ##[1:$] a);
endmodule
