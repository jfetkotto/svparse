
primitive p1(o, a, b);
    output o;
    input a, b;
    table
        0 1 : B ;
        0 B : 1 ;
    endtable
endprimitive

primitive p2(o, a, b);
    output o;
    reg o;
    input a, b;
    table
        0 1 : 0 : B ;
    endtable
endprimitive
