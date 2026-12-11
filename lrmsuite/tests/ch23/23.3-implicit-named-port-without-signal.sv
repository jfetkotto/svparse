// lrm: 23.3.2.3
// expect: error
// kind: semantic
module sub (input a); endmodule
module top; sub u (.a); endmodule
