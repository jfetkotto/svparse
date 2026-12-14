
module m(input clk, a);
    sequence s;
        @(posedge clk) a;
    endsequence

    always @(posedge clk) begin
        if (s.matched()) begin end
    end
endmodule
