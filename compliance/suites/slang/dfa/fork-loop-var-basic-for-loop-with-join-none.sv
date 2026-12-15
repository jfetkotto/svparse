
module m;
    task automatic do_something(int x); endtask
    initial begin
        for (int i = 0; i < 4; i++) begin
            fork
                do_something(i);
            join_none
        end
    end
endmodule
