
module m;
    int j;
    int g;
    initial begin
        j <= (#2 2);
        g = 1 + #2 2;
    end

    localparam int i = foo();
    function int foo;
        int j;
        j = #2 2;
        return j;
    endfunction
endmodule
