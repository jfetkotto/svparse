
module m;
    initial begin
        // No step expression that increments i; only body does it.
        for (int i = 0; i < 10; ) begin
            i++;
        end
    end
endmodule
