// lrm: 23.3.3.5
// expect: error
// kind: semantic
// error-line: 6
module sub (input logic a [4]); endmodule
module top; logic x [5]; sub u (.a(x)); endmodule
