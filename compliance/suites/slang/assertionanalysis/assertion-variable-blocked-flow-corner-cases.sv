
module m(input a, b, c, d, int e, data, data1, data2, logic clk);
    sequence s1;
        int x;
        ((((a, x = 1) intersect (b, x = 1)) ##0 (b, x = 1)) intersect a) ##1 x == 1;
    endsequence

    sequence s2;
        int x;
        (((a, x = 1) intersect (b, x = 1) ##0 (b, x = 1)) intersect a) ##1 x == 1;
    endsequence

    sequence s3;
        int x;
        ((a, x = 1)[*0] intersect (a, x = 1)) ##1 x == 1;
    endsequence

    sequence s4(x);
        (1, x = 1);
    endsequence

    sequence s5;
        int x;
        (s4(x)[*0] intersect (a, x = 1)) ##1 x == 1;
    endsequence

    assert property (@(posedge clk) s1);
    assert property (@(posedge clk) s2);
    assert property (@(posedge clk) s3);
    assert property (@(posedge clk) s5);
endmodule
