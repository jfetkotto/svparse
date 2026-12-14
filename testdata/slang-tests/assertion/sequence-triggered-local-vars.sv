
module m;
    sequence s1(sequence a);
        ##1 a.triggered;
    endsequence

    sequence s2(a);
        s1(a);
    endsequence

    sequence s3(local int foo); 1; endsequence
    sequence s4;
        s2(s3(1));
    endsequence

    sequence s5(a, event b, sequence c);
        a > 0 ##1 c ##1 @b 1;
    endsequence

    event e;
    sequence s6;
        int i;
        logic j;
        s5(i + 1, e, i + 1 > 0).triggered ##1 s5(i, e, j).triggered;
    endsequence
endmodule
