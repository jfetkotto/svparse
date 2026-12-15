
module m;
    int i;
    logic [3:0] a;
    logic b, c;

    always_comb begin
        c = i < 5 && i > 10;
        c = i != 1 || i != 2;
        c = i == 1 && i == 2;
        c = i > 5 || i < 10;
        c = (i < 5) & (i > 10);
        c = i == 1 || i != 1;
        c = 5 > i && 10 < i;
        c = a <= 3 && a >= 12;
        c = b === 1'b0 || b !== 1'b0;

        // None of these warn.
        c = i >= 5 && i <= 10;
        c = i < 5 || i > 10;
        c = i < 5 && a > 10;
        c = i == 1 || i == 2;
        c = i != 1 && i != 2;
        c = b === 1'b1 || b === 1'b0;
        c = b === 1'b1 || b != 1'b1;
        c = b === 1'b1 || b !== 1'b0;
    end
endmodule
