
`define COVER(LABEL, SEQ, CLK, RST) \
    LABEL: cover property(p_cover(SEQ, CLK, RST));

property p_cover(seq, clk, rst=1'b0);
    @(posedge clk) disable iff (rst) seq;
endproperty

module m;
    logic clk, rst;
    logic [1:0] a, b;
    logic [1:0] x, y;

    `COVER(A, a | b, clk, rst)
    `COVER(B, x | y, clk, rst)
endmodule

module top;
    m m1();
    m m2();
endmodule
