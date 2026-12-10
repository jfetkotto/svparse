module dleaf #(parameter int W = 4) (input logic clk, input logic [W-1:0] en = '1, output logic q);
  assign q = &en & clk;
endmodule
module top (input logic clk, output logic y, output logic z);
  dleaf u0 (.clk(clk), .q(y));                  // want
  dleaf u1 (.clk, .q(z), .*);                   // want
endmodule
