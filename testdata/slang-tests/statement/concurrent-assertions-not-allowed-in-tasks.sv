
module m(input clk, a);
    task t;
        assert property (@(posedge clk) a == 1);
    endtask
endmodule
