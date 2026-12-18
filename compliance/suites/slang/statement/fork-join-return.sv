
module m;
    task wait_20;
        fork
            # 20;
            return; // Illegal: cannot return; task lives in another process
        join_none
    endtask
endmodule
