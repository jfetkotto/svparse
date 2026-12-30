// lrm: 11.5.3 6.5 23.10
// expect: pass
// The W of each instance leaves e[7:4] to the other assignment.
module m #(parameter int W = 8) (output logic [7:0] e);
  assign e[W-1:0] = '0;
  assign e[7-:4] = '1;
endmodule
module top (output logic [7:0] a, b);
  m #(.W(4)) t (.e(a));
  m #(.W(3)) u (.e(b));
endmodule
