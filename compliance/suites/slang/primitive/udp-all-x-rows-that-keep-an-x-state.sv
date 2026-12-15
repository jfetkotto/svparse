
primitive p1(output reg q, input a, b);
    table
        x x : x : - ;
    endtable
endprimitive

primitive p2(output reg q, input a, b);
    table
        x x : ? : - ;
    endtable
endprimitive

primitive p3(output reg q, input a, b);
    table
        x x : 0 : - ;
    endtable
endprimitive
