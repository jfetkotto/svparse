// lrm: 23.3.3.8
// expect: pass
module sub (input logic signed [3:0] a, output logic signed [3:0] b); endmodule
module top;
  logic signed [3:0] x, y;
  sub u (.a(x), .b(y));
endmodule
