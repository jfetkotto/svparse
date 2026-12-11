// lrm: 23.3.3
// expect: error
// kind: semantic
module sub (output wire b); endmodule
module top; sub u (.b(1'b0)); endmodule
