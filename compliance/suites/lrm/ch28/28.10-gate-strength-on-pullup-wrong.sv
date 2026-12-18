// lrm: 28.10
// expect: error
// kind: semantic
// error-line: 6
// pullup takes a strength1 only.
module m; wire y; pullup (strong0) (y); endmodule
