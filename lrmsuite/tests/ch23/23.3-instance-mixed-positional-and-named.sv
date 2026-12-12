// lrm: 23.3.2
// expect: error
// kind: syntax
// error-line: 6
module sub (input a, b); endmodule
module top; logic x; sub u (x, .b(x)); endmodule
