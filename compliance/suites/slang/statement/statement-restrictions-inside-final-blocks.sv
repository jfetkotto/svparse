
task t; endtask
module m;
    final begin
        int i;
        i = #1 3;
        @(posedge i) i = 1;
        fork join_any
        t();
        wait fork;
        expect(i == 0);
    end
endmodule
