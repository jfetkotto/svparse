// lrm: 28.3.3
// expect: error
// kind: syntax
// error-line: 5
module m; wire a, y; and #(1, 2, 3, 4) (y, a, a); endmodule
