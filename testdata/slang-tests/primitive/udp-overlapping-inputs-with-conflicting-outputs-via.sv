
primitive p1(o, a, b);
    output o; reg o;
    input a, b;
    table
    1 0 : ? : - ;
    1 0 : 1 : 0 ;
    endtable
endprimitive
primitive p2(o, a, b);
    output o; reg o;
    input a, b;
    table
    1 0 : 0 : 1 ;
    1 0 : b : - ;
    endtable
endprimitive
primitive p3(o, a, b);
    output o; reg o;
    input a, b;
    table
    0 ? : ? : - ;
    0 1 : 0 : 1 ;
    endtable
endprimitive
primitive p4 (q, clk, d);
    output reg q;
    input clk, d;
    table
    r    0   : ?   :  0;
    *    ?   : b   :  -;
    endtable
endprimitive
