
module top;
    logic clk;
    checker c;
        always_ff @(posedge clk) #1 $display("x");
    endchecker
    c i1();
endmodule
