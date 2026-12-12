// lrm: 23.3.3.7.1 23.3.3.7.2
// expect: pass
module sub (input wire a, output wire b); endmodule
module top;
  interconnect ic1, ic2;
  wire x;
  sub u (.a(ic1), .b(ic2));
  assign x = 1'b0;
endmodule
