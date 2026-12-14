
sequence s1(local output int x, y);
    ##1 (1, x = 1, y = 2);
endsequence

sequence s2;
    int foo;
    s1(foo, foo);
endsequence

module m(input clk);
    assert property (@(posedge clk) s2);
endmodule
