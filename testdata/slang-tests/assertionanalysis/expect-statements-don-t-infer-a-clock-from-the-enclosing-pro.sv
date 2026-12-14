
module m1(input logic clk, a, b);
    always @(posedge clk) expect (a ##1 b);
    always @(posedge clk) expect (@(posedge clk) a ##1 b);
endmodule

module m2(input logic clk, a, b);
    default clocking @(negedge clk); endclocking
    always @(posedge clk) expect (a ##1 b);
    task automatic t; expect (a ##1 b); endtask
endmodule

module top(input logic clk, a, b);
    m1 u1(.*);
    m2 u2(.*);
endmodule
