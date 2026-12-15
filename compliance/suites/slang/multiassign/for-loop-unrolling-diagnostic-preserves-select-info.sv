
module m;
    logic [3:0] a;
    always_comb a[2] = 1;
    always_comb begin
        for (int i = 0; i < 3; i++)
            a[i] = 1;
    end
endmodule
