
interface I;
    logic clk;
    logic [31:0] a;

    default clocking cb @(posedge clk);
        output a;
    endclocking

endinterface

class C;
    virtual I intf;
    rand bit b;

    virtual task t();
        fork begin
            for (int i = 0; i < 4; i++) begin
                intf.cb.a[10] <= b;
                if (b) begin
                    #100;
                    intf.cb.a[10] <= '0;
                end
                #100;
            end
        end join_none
    endtask
endclass
