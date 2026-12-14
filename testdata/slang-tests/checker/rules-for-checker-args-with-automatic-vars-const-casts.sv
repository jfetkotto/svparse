
module m(input clk);
    checker c(a, b, e);
        bit c;
        always_comb c = a;

        bit d;
        assign d = b;

        covergroup cg;
            coverpoint e;
        endgroup
    endchecker

    logic foo[4];
    initial begin
        automatic int bar;
        c c1(foo[bar], 1 + const'(foo[0]), 1 + const'(foo[1]));
    end
endmodule
