
module m;
    int limit;
    initial begin
        limit = 10;
        for (int i = 0; i < limit; ) begin
            i++;
            limit--;
        end
    end
endmodule
