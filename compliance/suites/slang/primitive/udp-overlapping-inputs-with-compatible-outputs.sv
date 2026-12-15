
primitive X1 (q, clk, d, _c, _s);
    output reg q;
    input clk, d, _c, _s;
    table
    // clk in  _c  _s  : Qt  : Qt+1
    r    0    1   1  : ?   :  0;
    *    0    ?   1  : 0   :  -;
    endtable
endprimitive
primitive X2 (q, a, b);
    output reg q;
    input a, b;
    table
    1 0 : ? : - ;
    1 0 : 1 : 1 ;
    0 1 : b : - ;
    0 1 : 0 : 0 ;
    0 0 : 1 : 1 ;
    0 0 : ? : - ;
    endtable
endprimitive
primitive X3 (q, clk, d);
    output reg q;
    input clk, d;
    table
    r    0   : ?   :  0;
    r    1   : ?   :  1;
    n    ?   : ?   :  -;
    ?    *   : ?   :  -;
    endtable
endprimitive
