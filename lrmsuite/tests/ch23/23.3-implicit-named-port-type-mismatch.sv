// lrm: 23.3.2.3
// expect: error
// kind: semantic
module sub (input logic [3:0] a); endmodule
module top; logic [7:0] a; sub u (.a); endmodule
