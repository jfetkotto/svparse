
module m;
    clocking cb @(posedge clk);
        default input output;
        default;
        default inout;
    endclocking

    clocking @(posedge clk); endclocking
endmodule
