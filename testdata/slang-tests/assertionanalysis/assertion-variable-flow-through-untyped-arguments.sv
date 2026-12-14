
module m(input a, b, c, d, int e, data, data1, data2, clk);
    sequence s1(x, y);
        (x, y = a) ##1 y == 0;
    endsequence

    sequence s2;
        int x, y;
        (1, x = a) ##1 s1(x, y) ##1 x == y;
    endsequence

    assert property (@(posedge clk) s2);
endmodule
