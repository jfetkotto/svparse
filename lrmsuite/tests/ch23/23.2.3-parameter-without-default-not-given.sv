// lrm: 23.2.3
// expect: error
// kind: semantic
// error-line: 5 6
module sub #(parameter int P) (); endmodule
module m; sub u (); endmodule
