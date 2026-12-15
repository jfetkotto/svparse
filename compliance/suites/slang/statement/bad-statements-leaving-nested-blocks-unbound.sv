
module m;
    int x;
    event e;
    logic clk;

    task t1;
        x = 1;
        wait_order(e, foo) begin int l; end
    endtask

    task t2;
        x = 1;
        assert property (@(posedge clk) x) begin int l; end
    endtask

    task t3;
        wait_order(e) wait_order(e, bar) begin int l; end
    endtask

    task t4;
        wait_order(e) x = 1; else wait_order(e, baz) begin int l; end
    endtask
endmodule
