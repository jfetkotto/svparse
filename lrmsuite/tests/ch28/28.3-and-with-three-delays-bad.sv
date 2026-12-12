// lrm: 28.3.3
// expect: error
// kind: semantic
// error-line: 7
// An and gate takes at most two delays (rise and fall), as it cannot go to
// the high impedance state.
module m; wire a, b, y; and #(1, 2, 3) (y, a, b); endmodule
