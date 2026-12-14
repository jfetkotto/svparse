
interface intf(
    input clk
);

    default clocking cb @(posedge clk);
    endclocking

    task zeroDelay();
        ##0;
    endtask

endinterface
