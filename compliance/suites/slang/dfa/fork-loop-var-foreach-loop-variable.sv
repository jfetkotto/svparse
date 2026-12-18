
module m;
    task automatic do_something(int x); endtask
    initial begin
        int arr[4];
        foreach (arr[i]) begin
            fork
                do_something(i);
            join_none
        end
    end
endmodule
