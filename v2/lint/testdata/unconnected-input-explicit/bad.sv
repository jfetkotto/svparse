module leaf (input logic clk, input logic d, output logic q);
  assign q = d & clk;
endmodule
module dleaf (input logic clk, input logic en = 1'b1, output logic q);
  assign q = en & clk;
endmodule
module top (input logic clk, output logic y, output logic z);
  leaf u0 (.clk(clk), .d(), .q(y));             // want
  dleaf u1 (.clk(clk), .en(), .q(z));           // want
  leaf u_arr [1:0] (.clk(clk), .d(), .q());     // want
endmodule
`unconnected_drive pull1
module pleaf (input logic clk, input logic d, output logic q);
  assign q = d & clk;
endmodule
`resetall
module top_pulled (input logic clk, output logic y);
  pleaf u0 (.clk(clk), .d(), .q(y));            // want
endmodule
