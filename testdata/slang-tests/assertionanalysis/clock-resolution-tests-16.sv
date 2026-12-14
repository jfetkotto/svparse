
module m;
    sequence s (clk1, clk2);
        @clk1 1 and @clk2 1;
    endsequence

    wire clk;
    checker c(ck = $inferred_clock);
        assert property (s(posedge clk, ck));
    endchecker

    if (1) begin
        wire clk;
        always @(posedge clk) begin
            c c1();
        end
    end
endmodule
