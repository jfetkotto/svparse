// lrm: 23.3.3.5
// expect: pass
module sub (input logic [1:0] a); endmodule
module top; logic [5:0] x; sub u [2:0] (.a(x)); endmodule
