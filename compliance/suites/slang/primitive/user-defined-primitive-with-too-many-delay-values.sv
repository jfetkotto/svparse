
primitive p(o, a);
    output o;
    input a;
    table 0 : 1; 1 : 0; endtable
endprimitive

module m;
    logic x, y;
    p #(1, 2, 3, 4) i1(x, y);
endmodule
