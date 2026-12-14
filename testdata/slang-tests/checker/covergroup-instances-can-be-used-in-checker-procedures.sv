
module m(input clk);
    checker c;
        covergroup cg;
        endgroup

        cg cg1 = new;
        cg cg2;
        always_comb begin
            cg1.sample();
            cg2 = cg1;
        end
    endchecker

    initial begin
        c c1();
    end
endmodule
