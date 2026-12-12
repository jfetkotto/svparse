// lrm: A.4
// expect: pass
module sub #(parameter int W = 1) (input logic a, output logic y); endmodule
module m;
  logic a, y1, y2, y, y4;
  logic [1:0] y5;
  sub #(.W(2)) u1 (.a(a), .y(y1));
  sub u2 (a, y2);
  sub u3 (.*);
  sub u4 (a, y4);
endmodule
