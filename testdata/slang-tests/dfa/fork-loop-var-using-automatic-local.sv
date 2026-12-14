
module m;
    task automatic do_something(int x); endtask
    initial begin
        for (int i = 0; i < 4; i++) begin
            fork
                automatic int inst = i;
                do_something(inst);
            join_none
        end
    end
endmodule
