// lrm: 23.10.2
// expect: error
// kind: semantic
// error-line: 6
module sub #(parameter type T = int) (); endmodule
module top; sub #(.T(5)) u (); endmodule
