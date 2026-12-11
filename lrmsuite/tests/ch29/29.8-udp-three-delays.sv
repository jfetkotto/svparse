// lrm: 29.8
// expect: error
// kind: semantic
primitive p (output y, input a); table 0 : 1; endtable endprimitive
module m; wire a, y; p #(1, 2, 3) u (y, a); endmodule
