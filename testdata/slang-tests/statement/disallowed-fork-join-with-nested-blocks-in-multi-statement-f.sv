
module m;
    int x;
    function void f1;
        x = 1;
        fork
            begin
                int l;
            end
        join
    endfunction

    function void f2;
        fork
            for (int i = 0; i < 2; i++) x = i;
        join_any
        x = 1;
    endfunction

    function void f3;
        x = 1;
        fork
            begin
                int l;
                foo = 1;
                #1 l = 2;
            end
        join
    endfunction

    always_comb begin
        x = 1;
        fork
            begin
                int l;
                bar = 1;
            end
        join
    end
endmodule
