
module m;
    bit clk;
    logic [1:0] a;
    covergroup cg @(posedge clk);
        cp_a : coverpoint a {
            option.cross_auto_bin_max = 0;
        }
    endgroup
    cg c = new;
endmodule
