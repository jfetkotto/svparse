
primitive p1(output reg q, input a); initial q = 1'h1; table 0 : ? : 1; 1 : ? : 0; endtable endprimitive
primitive p2(output reg q, input a); initial q = 1'd1; table 0 : ? : 1; 1 : ? : 0; endtable endprimitive
primitive p3(output reg q, input a); initial q = 1'o0; table 0 : ? : 1; 1 : ? : 0; endtable endprimitive
primitive p4(output reg q, input a); initial q = 'b1; table 0 : ? : 1; 1 : ? : 0; endtable endprimitive
primitive p5(output reg q, input a); initial q = (1); table 0 : ? : 1; 1 : ? : 0; endtable endprimitive
primitive p6(output reg q, input a); initial q = 1'b1; table 0 : ? : 1; 1 : ? : 0; endtable endprimitive
primitive p7(output reg q, input a); initial q = 1'BX; table 0 : ? : 1; 1 : ? : 0; endtable endprimitive
primitive p8(output reg q, input a); initial q = 0; table 0 : ? : 1; 1 : ? : 0; endtable endprimitive
