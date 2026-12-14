
logic x,y,clk;
sequence s1 (event ev);
    @(ev) x ##1 y;
endsequence

module m;
    assert property (@(posedge clk) s1((x and y)));
    assert property (@(posedge clk) s1((x ##1 y)));
    assert property (@(posedge clk) s1((not x)));
    assert property (@(posedge clk) s1(((x |-> y) or y)));
endmodule
