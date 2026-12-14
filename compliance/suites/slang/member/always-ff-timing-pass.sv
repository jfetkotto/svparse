
module x;
reg a;
wire clk;
always_ff @(posedge clk)
  a <= #1 1'b0;
endmodule
