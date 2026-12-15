
property p(seq, clk, rst=1'b0);
    @(posedge clk) disable iff (rst) seq;
endproperty

module top;
    logic clk, rst;
    logic [1:0] a, b;

    // These don't warn
    A: cover property(p(a & b, clk, rst));
    B: cover property(@(posedge clk) disable iff (rst) a & b);

    // These do
    C: cover property(p(a + b, clk, rst));
    D: cover property(@(posedge clk) disable iff (rst) a + b);
endmodule
