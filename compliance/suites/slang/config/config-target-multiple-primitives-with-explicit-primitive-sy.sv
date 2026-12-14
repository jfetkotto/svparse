
config cfg1;
    design top;
    instance top.b1 use p1;
    instance top.b2 use p1;
endconfig

primitive p1 (output c, input a, b);
    table 00:0; endtable
endprimitive

module top;
    wire a, b, c;
    bar (supply0, pull1) b1(c, a, b), b2(c, a, b);
endmodule
