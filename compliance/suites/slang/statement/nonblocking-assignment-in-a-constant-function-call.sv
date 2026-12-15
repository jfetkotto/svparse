
module m;
    function int f(int a);
        int l;
        l = 0;
        l <= a;
        return l;
    endfunction

    localparam int P = f(7);

    // Not a constant call, so this is fine.
    int x;
    initial x = f(3);
endmodule
