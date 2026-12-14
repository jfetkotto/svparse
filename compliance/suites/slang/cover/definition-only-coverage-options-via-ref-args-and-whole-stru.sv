
module top;
    bit clk;
    int a;
    covergroup cg @(posedge clk);
        option.per_instance = 1;
        type_option.strobe = 1;
        cp: coverpoint a { option.auto_bin_max = 4; }
        cp2: coverpoint clk;
        cr: cross cp, cp2;
    endgroup
    cg c = new, d = new;

    task automatic setbit(ref bit x); x = 1; endtask
    task automatic setint(ref int x); x = 90; endtask
    task automatic rdbit(const ref bit x); endtask

    initial begin
        setbit(c.option.per_instance);
        setbit(cg::type_option.strobe);
        c.option = d.option;
        c.cp.option = d.cp.option;

        setint(c.option.goal);
        rdbit(c.option.per_instance);
        c.option.goal = d.option.goal;
        c.option.goal++;
        c.cp.option.goal = 3;
        setint(cg::type_option.goal);
        c.cr.option = d.cr.option;
        c.cr.type_option = d.cr.type_option;
    end
endmodule
