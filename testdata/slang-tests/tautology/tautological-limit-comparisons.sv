
`define LIMIT 15
module m;
    logic [3:0] a;
    logic c;

    always_comb begin
        c = a >= 0;
        c = a < 0;
        c = a <= 15;
        c = a > 15;
        c = a > `LIMIT;
        c = a >= 1;
    end

    initial begin
        for (logic [3:0] i = 15; i >= 0; i--) begin end
    end
endmodule
