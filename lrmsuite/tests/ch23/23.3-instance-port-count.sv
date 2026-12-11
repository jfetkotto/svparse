// lrm: 23.3.2.1
// expect: error
// kind: semantic
module sub (input a); endmodule
module top; logic x, y; sub u (x, y); endmodule
