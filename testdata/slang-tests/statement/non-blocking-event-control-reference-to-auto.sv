
module m;
    initial begin
        automatic int i;
        int j;
        j <= #i 1;
        j <= @(i) 1;
    end
endmodule
