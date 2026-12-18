
module m;
    logic clk, a, b, c, d;
    assert property (@(posedge clk) (a[*3] ##1 b) intersect (c ##1 d));
    assert property (@(posedge clk) (a[*3] ##1 b) intersect (c ##3 d));
endmodule
