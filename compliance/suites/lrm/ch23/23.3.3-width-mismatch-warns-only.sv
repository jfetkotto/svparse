// lrm: 23.3.3
// expect: pass
// A width mismatch across a port is legal (the value is extended or
// truncated); it is a lint matter, not a compile error.
module sub (input logic [3:0] a); endmodule
module top; logic [7:0] x; sub u (.a(x)); endmodule
