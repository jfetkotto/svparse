
module m(input clk);
    int j;
    assign j = 1;
    clocking cb2 @clk;
        output j;
    endclocking
endmodule
