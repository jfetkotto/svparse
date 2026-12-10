module dleaf (input logic clk, input logic en = 1'b1, output logic q);
  assign q = en & clk;
endmodule
module leaf (input logic clk, input logic d, output logic q);
  assign q = d & clk;
endmodule
module top (input logic clk, input logic en, output logic y, output logic z, output logic w);
  dleaf u0 (.clk(clk), .en(1'b0), .q(y));
  dleaf u1 (.*, .q(z));
  dleaf u2 (.clk(clk), .en(), .q(w));
  leaf u3 (.clk(clk), .q(w));
endmodule
