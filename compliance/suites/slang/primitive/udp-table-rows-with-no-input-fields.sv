
primitive p1(output o, input a);
  table
    : 1 ;
  endtable
endprimitive

primitive p2(output reg o, input a);
  table
    : 0 : 1 ;
  endtable
endprimitive

primitive p3(output o, input a);
  table
    0 : 0 ;:
  endtable
endprimitive
