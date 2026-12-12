module leaf (input logic clk, input logic d, output logic q);
  assign q = d & clk;
endmodule
module dleaf (input logic clk, input logic en = 1'b1, output logic q);
  assign q = en & clk;
endmodule
module top (input logic clk, input logic a, output logic y, output logic z);
  leaf u0 (.clk(clk), .d(a), .q());
  leaf u1 (.clk(clk), .q(y));
  dleaf u2 (.clk(clk), .q(z));
endmodule
