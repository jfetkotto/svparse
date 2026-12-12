// lrm: 23.3
// expect: error
// kind: semantic
// error-line: 6
module sub; endmodule
module top; sub u (); sub u (); endmodule
