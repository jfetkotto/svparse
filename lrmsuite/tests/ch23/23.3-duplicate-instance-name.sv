// lrm: 23.3
// expect: error
// kind: semantic
module sub; endmodule
module top; sub u (); sub u (); endmodule
