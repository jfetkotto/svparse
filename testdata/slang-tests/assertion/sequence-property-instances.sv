
module m;
    assert property (n.a(3));
    assert property (b);

    logic c, d;
    sequence b;
        ##1 c ##1 d;
    endsequence
endmodule

module n;
    logic c, d;
    property a(int i, foo = 1);
        ##1 c ##1 d ##1 i > 0;
    endproperty
endmodule
