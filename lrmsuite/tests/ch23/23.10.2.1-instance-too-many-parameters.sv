// lrm: 23.10.2.1
// expect: error
// kind: semantic
// error-line: 6
module sub #(parameter int P = 1) (); endmodule
module top; sub #(1, 2) u (); endmodule
