
module m;
    bit clk;
    bit [7:0] a;
    real r;
    covergroup cg @(posedge clk);
        cp: coverpoint a { option.weight = get_inst_coverage() > 0 ? 1 : 2; }
    endgroup
    cg c = new;

    class C;
        bit [7:0] x;
        covergroup g;
            coverpoint x;
        endgroup
        function new; g = new; endfunction
        function void f; g.sample(); g.start(); endfunction
    endclass

    initial begin
        r = cg::get_inst_coverage();
        r = cg::cp::get_inst_coverage();
        cg::start();
        cg::stop();
        cg::sample();
        cg::set_inst_name("x");

        r = cg::get_coverage();
        r = cg::cp::get_coverage();
        r = c.get_inst_coverage();
        r = c.cp.get_inst_coverage();
        c.start();
        c.sample();
        c.set_inst_name("x");
    end
endmodule
