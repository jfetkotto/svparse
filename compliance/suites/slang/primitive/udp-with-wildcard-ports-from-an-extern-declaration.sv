
extern primitive s1(output reg o, input a);
primitive s1(.*);
    table
        0 : ? : 1;
        r : ? : 0;
        1 : ? : -;
    endtable
endprimitive

extern primitive c1(output o, input a);
primitive c1(.*);
    table
        0 : 1;
        1 : 0;
    endtable
endprimitive

extern primitive s2(output reg o, input a);
primitive s2(.*);
    table
        0 : 1;
    endtable
endprimitive

extern primitive c2(output o, input a);
primitive c2(.*);
    table
        0 : 1 : 1;
        (01) : 0;
        1 : -;
    endtable
endprimitive

module top;
    wire o1, o2, o3, o4;
    reg a;
    s1 u1(o1, a);
    c1 u2(o2, a);
    s2 u3(o3, a);
    c2 u4(o4, a);
endmodule
