// lrm: 28.10
// expect: error
// kind: semantic
// error-line: 5
module m; wire a, y; pullup (y, a); endmodule
