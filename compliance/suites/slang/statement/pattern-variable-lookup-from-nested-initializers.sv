
module m;
    int i;
    initial begin
        if (i matches .a) begin
            begin
                automatic int b = a;
            end
        end
    end
endmodule
