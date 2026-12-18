
module m;
    task automatic do_something(int x, int y); endtask
    initial begin
        for (int i = 0; i < 4; i++) begin
            for (int j = 0; j < 4; j++) begin
                fork
                    do_something(i, j);
                join_none
            end
        end
    end
endmodule
