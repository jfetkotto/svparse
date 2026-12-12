// lrm: 28.3.2
// expect: error
// kind: semantic
// error-line: 5
module m; wire a, b, y; and (highz0, highz1) (y, a, b); endmodule
