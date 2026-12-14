
module m;
    function automatic int f;
        int a[];
        a = new[-1];
        return 0;
    endfunction
    localparam int p = f();
endmodule
