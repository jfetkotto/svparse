// lrm: 29.3.3
// expect: error
// kind: semantic
// error-line: 6
primitive p (output q, input d);
  initial q = 1'b0;
  table 0 : 1; endtable
endprimitive
