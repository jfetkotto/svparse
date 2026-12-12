module leaf (input logic clk, input logic d, output logic q);
  assign q = d & clk;
endmodule
module dleaf (input logic clk, input logic en = 1'b1, output logic q);
  assign q = en & clk;
endmodule
module top (input logic clk, input logic d, output logic q, input logic a);
  logic y, z;
  leaf u0 (.clk(clk), .d(a), .q());
  leaf u1 (.*);
  leaf u2 (.clk, .d(a), .q(z));
  leaf u3 (clk, a, y);
  leaf u4 (.clk(clk), .d(), .q(y));
  dleaf u5 (.clk(clk), .q(y));
  dleaf u6 (.clk(clk), .en(), .q(y));
  for (genvar i = 0; i < 2; i++) begin : g
    logic o;
    leaf u (.clk(clk), .d(a), .q(o));
  end
endmodule
`unconnected_drive pull0
module pleaf (input logic clk, input logic d, output logic q);
  assign q = d & clk;
endmodule
`nounconnected_drive
module top_pulled (input logic clk, output logic y);
  pleaf u0 (.clk(clk), .q(y));
endmodule
