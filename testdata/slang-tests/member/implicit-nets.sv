
module n(input logic a, output b);
endmodule

module m;
    n n1(asdf, asdf);
    n n2(.a(asdf), .b(foobar));

    assign foo = 1, bar = 0;

    reg i;
    assign tmp = i;

    int k = 5;
endmodule
