// lrm: 28.3.4
// expect: error
// kind: semantic
// error-line: 5
module m; wire a, b, y; and g (y, a, b); or g (y, a, b); endmodule
