// lrm: 29.3.4
// expect: error
// kind: semantic
// error-line: 12
// A table row has one field for each input, which the declarations of a (.*)
// primitive give.
extern primitive p(o, a, b);
primitive p(.*);
  output o;
  input a, b;
  table
    0 : 0;
  endtable
endprimitive
