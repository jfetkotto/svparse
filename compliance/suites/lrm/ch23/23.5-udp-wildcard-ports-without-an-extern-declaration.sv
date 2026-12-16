// lrm: 23.5
// expect: error
// kind: semantic
// error-line: 6
// A primitive written with (.*) takes its ports from an extern declaration too.
primitive p(.*);
  output o;
  input a;
  table 0 : 1; endtable
endprimitive
