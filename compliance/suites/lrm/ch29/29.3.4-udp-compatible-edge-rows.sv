// lrm: 29.3.4 29.9
// expect: pass
primitive p (output reg q, input clk, data);
  table
    r 1 : 0 : 0;
    p 1 : 0 : -;
    f 1 : 0 : 1;
    ? r : 0 : 1;
    1 1 : 0 : 1;
  endtable
endprimitive
