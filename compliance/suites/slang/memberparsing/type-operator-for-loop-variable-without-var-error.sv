
module m;
    int x;
    initial begin
        for (type(x) i = 0; i < 2; i++) begin end
        for (var type(x) i = 0; i < 2; i++) begin end
    end
endmodule
