// lrm: 23.3 23.3.1 23.3.2
// expect: pass
module sub #(parameter int P = 1) (input logic a, output wire b); endmodule
module top;
  logic a, c;
  wire b, d;
  sub u1 (a, b);
  sub #(2) u2 (a, b);
  sub #(.P(3)) u3 (.a(a), .b(b));
  sub u4 [3:0] (a, b);
  sub u5 (.a, .b);
  sub u6 (.*);
  sub u7 (a, b), u8 (c, d);
  sub #(.P(1)) u9 (.a(), .b());
  sub u10 (.a(a & c), .b());
  sub u11 (.a(1'b0), .b(d));
endmodule
