// lrm: 23.10.1
// expect: error
// kind: semantic
// error-line: 6
module sub; localparam int L = 1; endmodule
module top; sub u (); defparam u.L = 2; endmodule
