// lrm: 29.8
// expect: error
// kind: semantic
primitive p (output y, input a, b); table 0 0 : 0; endtable endprimitive
module m; wire a, y; p u (y, a); endmodule
