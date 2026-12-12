// lrm: 23.10.1
// expect: error
// kind: semantic
// error-line: 6
module sub #(parameter int P = 1) (); endmodule
module top; sub u (); defparam u.Q = 2; endmodule
