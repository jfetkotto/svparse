
module m;
    logic clk, a, b;
    always @(posedge clk) begin
        assert (clk);
        assert property (a);
    end
    always @(posedge clk) begin
        b <= clk;
        assert property (a);
    end
endmodule
