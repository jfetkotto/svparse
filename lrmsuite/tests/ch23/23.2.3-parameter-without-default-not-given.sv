// lrm: 23.2.3
// expect: error
// kind: semantic
module sub #(parameter int P) (); endmodule
module m; sub u (); endmodule
