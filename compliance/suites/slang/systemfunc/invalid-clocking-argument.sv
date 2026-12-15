
module m;
    wire clk;
    wire integer i = $bits(@(posedge clk));
    wire logic j = $rose(clk, @clk strong(a));
endmodule
