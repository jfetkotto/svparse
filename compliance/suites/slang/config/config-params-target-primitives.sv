
config cfg1;
    design top;
    instance top.foo use p1;
    cell bar use p2;
    cell bar use #(.A(1));
    instance top.foo use #(.B(1));
endconfig

primitive p1 (output c, input a, b);
    table 00:0; endtable
endprimitive

primitive p2 (output c, input a, b);
    table 00:0; endtable
endprimitive

module top;
    wire a, b, c;
    f foo(c, a, b);
    bar bar(c, a, b);
endmodule
