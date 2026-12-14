
module m;
    function automatic int f;
        logic [3:0] v = 0;
        logic [1:0] w;
        w = v[-1:-2];
        return 0;
    endfunction
    localparam int p = f();
endmodule
