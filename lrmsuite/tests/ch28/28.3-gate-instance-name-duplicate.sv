// lrm: 28.3.4
// expect: error
// kind: semantic
module m; wire a, b, y; and g (y, a, b); or g (y, a, b); endmodule
