// lrm: 29.3.4
// expect: error
// kind: semantic
// error-line: 6
primitive p (output reg q, input d);
  table 0 : 0; endtable
endprimitive
