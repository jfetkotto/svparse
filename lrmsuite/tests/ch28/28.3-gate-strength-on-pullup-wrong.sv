// lrm: 28.10
// expect: error
// kind: semantic
// pullup takes a strength1 only.
module m; wire y; pullup (strong0) (y); endmodule
