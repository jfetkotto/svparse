// lrm: 23.3.3.5
// expect: pass
module sub (input logic a [4], output logic b [2][2]); endmodule
module top;
  logic x [4], y [2][2];
  sub u (.a(x), .b(y));
endmodule
