
module m;
    bit clk;
    logic [1:0] a, b;
    covergroup cg @(posedge clk);
        option.cross_auto_bin_max = 32;
        cp_a : coverpoint a;
        cp_b : coverpoint b;
        x : cross cp_a, cp_b {
            option.cross_auto_bin_max = 0;
        }
    endgroup
    cg c = new;
endmodule
