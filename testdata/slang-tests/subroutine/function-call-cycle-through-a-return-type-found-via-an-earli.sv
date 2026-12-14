
module m;
    localparam p = $bits(f);
    localparam int a = f();
    function logic [a-1:0] f; return 1; endfunction
endmodule
