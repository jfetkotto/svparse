
module m;
    logic [7:0] bar;

    assert property (s1($, 5));
    assert property (s1(bar, 9.2));
    assert property (s3(1));
    assert property (s4(1 and 1));

    sequence s1(a, int b);
        s2(a) ##1 bar[b:0] > 0;
    endsequence

    sequence s2(foo);
        1 ##[0:foo] 1 ##1 foo > 0;
    endsequence

    sequence s3(sequence a);
        1 ##[0:a] 1;
    endsequence

    sequence s4(foo);
        foo ##1 1 + foo;
    endsequence
endmodule
