// lrm: 29.8
// expect: error
// kind: semantic
// error-line: 17
// An instance of a (.*) primitive connects a terminal for each of its ports.
extern primitive p(o, a, b);
primitive p(.*);
  output o;
  input a, b;
  table
    0 0 : 0;
  endtable
endprimitive

module m;
  wire w, x;
  p u(w, x);
endmodule
