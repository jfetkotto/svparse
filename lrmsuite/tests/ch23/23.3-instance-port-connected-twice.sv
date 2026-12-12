// lrm: 23.3.2.2
// expect: error
// kind: semantic
// error-line: 6
module sub (input a); endmodule
module top; logic x; sub u (.a(x), .a(x)); endmodule
