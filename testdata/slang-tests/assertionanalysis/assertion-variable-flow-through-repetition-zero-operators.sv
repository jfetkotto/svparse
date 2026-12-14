
module m(input a, b, c, d, int e, data, data1, data2, clk);
    sequence s1;
        int x;
        (a, x = b)[*0] ##1 x == 0;
    endsequence

    sequence s2(y);
        (1, y = 2);
    endsequence

    sequence s3;
        int x;
        s2(x)[*1:$] ##1 x == 0;
    endsequence

     sequence s4;
        int x;
        s2(x)[*0] ##1 x == 0;
    endsequence

    assert property (@(posedge clk) s1);
    assert property (@(posedge clk) s3);
    assert property (@(posedge clk) s4);
endmodule
