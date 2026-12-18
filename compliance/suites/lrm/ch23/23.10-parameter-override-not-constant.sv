// lrm: 23.10.2
// expect: error
// kind: semantic
// error-line: 6
module sub #(parameter int P = 1) (); endmodule
module top; int x; sub #(.P(x)) u (); endmodule
