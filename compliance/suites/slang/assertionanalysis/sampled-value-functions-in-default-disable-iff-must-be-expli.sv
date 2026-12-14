
module m(input clk, a, en);
    default clocking @(posedge clk); endclocking
    default disable iff $rose(en);
    a1: assert property (a);

    if (1) begin : g
        default disable iff $fell(en);
        a2: assert property (a);
    end

    if (0) begin : g2
        default disable iff $stable(en);
        a3: assert property (a);
    end
endmodule

checker c(logic clk, a, en);
    default disable iff $changed(en);
    a1: assert property (@(posedge clk) a);
endchecker

module n(input clk, a, en);
    c c1(clk, a, en);
    always @(posedge clk) begin
        c c2(clk, a, en);
    end

    default disable iff $rose(en, @(posedge clk));
    a1: assert property (@(posedge clk) a);
endmodule

module top;
    logic clk, a, en;
    m m1(clk, a, en);
    m m2(clk, a, en);
    n n1(clk, a, en);
endmodule
