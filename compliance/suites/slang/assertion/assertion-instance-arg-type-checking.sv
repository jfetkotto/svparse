
module m;
    int foo[];
    assert property (a(1, 1 iff 1, foo, 1 and 1));
    assert property (a(1 iff 1, 1, 1.0));
    assert property (a(1, 1, foo[*]));

    int e;
    property a(sequence a, property b, int c[], untyped d = e);
        1;
    endproperty

    sequence b(int i, untyped j);
        1 ##[i:j] 1;
    endsequence

    assert property (b($, $));
endmodule
