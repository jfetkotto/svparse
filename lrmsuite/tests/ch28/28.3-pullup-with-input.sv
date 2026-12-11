// lrm: 28.10
// expect: error
// kind: semantic
module m; wire a, y; pullup (y, a); endmodule
