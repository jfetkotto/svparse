
module m;
    logic clk;
    always clk = #1 ~clk;
endmodule
