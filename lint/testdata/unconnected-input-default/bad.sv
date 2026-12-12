module dleaf #(parameter int W = 4) (input logic clk, input logic [W-1:0] en = '1, output logic q);
  assign q = &en & clk;
endmodule
module top (input logic clk, output logic y, output logic z);
  dleaf u0 (.clk(clk), .q(y));                  // want
  dleaf u1 (.clk, .q(z), .*);                   // want
endmodule
`unconnected_drive pull1
module pleaf (input logic clk, input logic d, output logic q);
  assign q = d & clk;
endmodule
`nounconnected_drive
module top_pulled (input logic clk, output logic y);
  pleaf u0 (.clk(clk), .q(y));                  // want
endmodule
