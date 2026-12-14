
module m;
    logic clk, a, b, y;
    always @(*) begin
        y = a;
        @(posedge clk)
            y = b;
    end
endmodule
