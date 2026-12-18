
module m;
    logic clk;
    global clocking cb @(posedge clk); default input #0; endclocking
endmodule
