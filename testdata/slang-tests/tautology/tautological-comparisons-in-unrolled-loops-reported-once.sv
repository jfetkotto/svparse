
module m;
    logic [3:0] a;
    logic e;
    initial begin
        for (int k = 0; k < 4; k++) begin
            e = a == 20;
        end
    end
endmodule
