
module m(input a, int b);
    always_comb begin
        if (a) begin
        end
        else begin
            int i, j;
            i = b;

            if (a) begin
                j = 1;
            end
        end
    end

    always_latch begin
        if (a) begin
        end
        else begin
            int i, j;
            i = b;

            if (a) begin
                j = 1;
            end
        end
    end
endmodule
