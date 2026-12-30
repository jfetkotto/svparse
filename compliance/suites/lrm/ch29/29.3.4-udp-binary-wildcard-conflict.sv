// lrm: 29.3.4 29.3.6
// expect: error
// kind: semantic
// error-line: 8 9
primitive p (output q, input a, b);
  table
    0 0 : 1;
    1 B : 0;
    1 0 : 1;
  endtable
endprimitive
