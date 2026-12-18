
module x1;
reg a;
wire clk;
always_ff @(posedge clk)
  #1 a <= 1'b0;
endmodule
module x2;
reg a;
wire clk;
always_ff @(posedge clk)
  a = #1 1'b0;
endmodule
