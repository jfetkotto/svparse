
module m;
    int foo[3] = '{default:0};
    int i = foo.sum(a) with (a + a.index);

    int bar[string] = '{"hello": 0};
    int k = bar.sum(b) with (b.index().atoi);
endmodule
