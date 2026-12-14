
module m;
    logic a, y;
    always_comb begin
        static logic temp = 0;
        y = a | temp;
    end
endmodule
