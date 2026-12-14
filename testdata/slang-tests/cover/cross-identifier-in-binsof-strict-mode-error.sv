
module m;
    logic clk, a, b, c;
    covergroup cg @(posedge clk);
        cp_a : coverpoint a { bins zero = {0}; bins one = {1}; }
        cp_b : coverpoint b { bins zero = {0}; bins one = {1}; }
        cp_c : coverpoint c { bins zero = {0}; bins one = {1}; }
        cp_a_cross_b : cross cp_a, cp_b;
        cp_nested : cross cp_a_cross_b, cp_c {
            bins with_c = binsof(cp_a_cross_b) && binsof(cp_c.one);
        }
    endgroup
    cg cg_inst = new();
endmodule
