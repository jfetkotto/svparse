
class C;
    rand int a;
    constraint c1 { a > 0; }
endclass

module m;
    int i, j;
    covergroup cg;
        cp: coverpoint i { bins b0 = {0}; }
        crs: cross cp, j { bins xb = binsof(cp.nosuch); }
    endgroup

    cg c = new;
    C obj = new;
    initial begin
        $display(c.cp.get_coverage(), c.crs.get_inst_coverage());
        $display(c.cp.b0);
        $display("%d", 1, c.cp);
        $write(c.crs);
        $display(obj.c1);
        c.cp.sample();
        c.crs.set_inst_name("x");
        $display(f(), , i);
        $display("%d", i, f());
        $info(f());
    end

    function void f(); endfunction
endmodule
