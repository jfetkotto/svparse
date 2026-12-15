
interface Blah;
    int i;
endinterface

interface Bus;
    logic clk;
    logic a;
    clocking cb @(posedge clk);
        output a;
    endclocking

    Blah blah();
endinterface

package P;
    class BFM;
        virtual Bus intf;
        task drive_txn();
            forever begin
                @(intf.cb);
                intf.cb.a <= 1'b1;
                intf.blah.i = 1;
            end
        endtask
    endclass
endpackage
