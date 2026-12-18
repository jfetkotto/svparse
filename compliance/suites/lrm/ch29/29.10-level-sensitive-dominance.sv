// lrm: 29.10
// expect: pass
primitive latch (output reg q, input d, en);
  table
    1 0 : ? : 0;
    1 1 : ? : 1;
    0 ? : ? : -;
  endtable
endprimitive
