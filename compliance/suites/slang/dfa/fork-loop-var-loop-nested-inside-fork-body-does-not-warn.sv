
module m;
    task automatic do_something(int x); endtask
    initial begin
        for (int i = 0; i < 4; i++) begin
            fork
                for (int j = 0; j < 4; j++) begin
                    do_something(j);
                end
            join_none
        end
    end
endmodule
