
module m;
    logic c;
    initial begin
        for (logic [2:0] k = 0; k < 4; k++) begin
            c = k == 9;
            c = k != k;
        end
    end
endmodule
