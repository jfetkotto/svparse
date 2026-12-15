
primitive p(o, a);
    output o;
    input a;
    table 0 : 1; 1 : 0; endtable
endprimitive

module m;
    wire x, y;
    p #(foo) i1(x, y);
    p #(1, bar) i2(x, y);
endmodule
