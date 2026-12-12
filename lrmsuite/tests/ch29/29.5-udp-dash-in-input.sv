// lrm: 29.3.6
// expect: error
// kind: semantic
// error-line: 6
primitive p (output reg q, input d);
  table - : ? : 0; endtable
endprimitive
