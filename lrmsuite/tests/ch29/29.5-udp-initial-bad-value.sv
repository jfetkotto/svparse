// lrm: 29.3.3
// expect: error
// kind: semantic
// error-line: 6
primitive p (output reg q, input d);
  initial q = 2;
  table 0 : ? : 0; endtable
endprimitive
