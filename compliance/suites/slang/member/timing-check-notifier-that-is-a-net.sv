
module m(input data, clk);
    wire nw;
    specify
        $setup(data, posedge clk, 10, nw);
    endspecify
endmodule
