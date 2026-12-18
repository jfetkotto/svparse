// lrm: 28.3.2
// expect: error
// kind: semantic
// error-line: 5
module m; wire a, b, y; and (strong0, weak0) (y, a, b); endmodule
