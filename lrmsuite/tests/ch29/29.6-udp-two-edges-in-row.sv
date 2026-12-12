// lrm: 29.6
// expect: error
// kind: semantic
// error-line: 6
primitive p (output reg q, input d, c);
  table (01) (01) : ? : 1; endtable
endprimitive
