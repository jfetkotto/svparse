
extern module m2 #(parameter int i = 1)(input a, int b);

module m2(.*);
endmodule

extern primitive p1(a, b);

primitive p1(.*);
    output a;
    input b;
    table 0:0; endtable
endprimitive

module m;
    logic a;
    int b;
    m2 #(3) inst(a, b);
    p1 p(a, b[0]);
endmodule
