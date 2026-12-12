// lrm: 23.3.3.5
// expect: error
// kind: semantic
// error-line: 7
// Each element of an array of instances gets 1/N of a bit-wide connection.
module sub (input logic [1:0] a); endmodule
module top; logic [4:0] x; sub u [2:0] (.a(x)); endmodule
