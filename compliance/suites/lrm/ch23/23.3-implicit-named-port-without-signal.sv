// lrm: 23.3.2.3
// expect: error
// kind: semantic
// error-line: 6
module sub (input a); endmodule
module top; sub u (.a); endmodule
