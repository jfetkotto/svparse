
interface I;
    logic clk;
endinterface

class C;
    event sys_clk;

    virtual I i;
    function virtual I get_intf();
        return i;
    endfunction

    task t();
        virtual I intf = get_intf();
        @(intf.clk);
        ->sys_clk;
    endtask
endclass

module top;
    I intf();
    C c = new;
    initial begin
        intf.clk = 0;
        c.i = intf;
        c.t();
        forever begin
            #1ns;
            intf.clk = ~intf.clk;
        end
    end
endmodule
