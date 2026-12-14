
module m(a);
    ref a;
    logic [3:0] a;

    always_comb a[3] = 1;

    always_comb begin
        for (int i = 0; i < 4; i++)
            a[i] = 1;
    end
endmodule

module top;
    logic [3:0] a;
    m m1(a);
endmodule
