
module m;
    logic [3:0] a;
    logic c;
    localparam bit P = 0;
    always_comb begin
        if (P)
            c = a == 20;
        else
            c = 0;
    end
endmodule
